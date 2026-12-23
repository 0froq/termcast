package plugins

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sync"
)

const maxLineBytes = 4 << 20

type conn interface {
	writeLine([]byte) error
	readLine() ([]byte, error)
	close() error
}

type spawnFunc func(Manifest, string) (conn, error)

type processConn struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout io.ReadCloser
	reader *bufio.Reader
	once   sync.Once
}

func startProcess(m Manifest, cwd string) (conn, error) {
	cmd := exec.Command(m.Command, m.Args...)
	if cwd != "" {
		cmd.Dir = cwd
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return nil, fmt.Errorf("stdout pipe: %w", err)
	}
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		_ = stdout.Close()
		return nil, fmt.Errorf("start %s: %w", m.Command, err)
	}
	return &processConn{
		cmd:    cmd,
		stdin:  stdin,
		stdout: stdout,
		reader: bufio.NewReaderSize(stdout, 64*1024),
	}, nil
}

func (p *processConn) writeLine(line []byte) error {
	_, err := p.stdin.Write(line)
	return err
}

func (p *processConn) readLine() ([]byte, error) {
	line, err := p.reader.ReadBytes('\n')
	if len(line) > maxLineBytes {
		return nil, fmt.Errorf("response line exceeds %d bytes", maxLineBytes)
	}
	if err != nil {
		if errors.Is(err, io.EOF) && len(line) > 0 {
			return line, nil
		}
		return nil, err
	}
	return line, nil
}

func (p *processConn) close() error {
	_ = p.stdin.Close()
	if p.cmd.Process != nil {
		_ = p.cmd.Process.Kill()
	}
	var err error
	p.once.Do(func() {
		err = p.cmd.Wait()
	})
	return err
}
