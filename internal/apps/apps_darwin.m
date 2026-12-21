//go:build darwin && cgo

#import <Cocoa/Cocoa.h>
#import <stdlib.h>
#import <string.h>

char* tc_running_apps_json(void) {
	@autoreleasepool {
		NSMutableArray *arr = [NSMutableArray array];
		for (NSRunningApplication *app in [[NSWorkspace sharedWorkspace] runningApplications]) {
			NSString *path = app.bundleURL ? app.bundleURL.path : @"";
			NSDictionary *entry = @{
				@"pid": @(app.processIdentifier),
				@"bundle_id": app.bundleIdentifier ?: @"",
				@"name": app.localizedName ?: @"",
				@"path": path ?: @"",
			};
			[arr addObject:entry];
		}
		NSError *err = nil;
		NSData *data = [NSJSONSerialization dataWithJSONObject:arr options:0 error:&err];
		if (!data) {
			return NULL;
		}
		NSString *s = [[NSString alloc] initWithData:data encoding:NSUTF8StringEncoding];
		if (!s) {
			return NULL;
		}
		char *out = strdup([s UTF8String]);
		[s release];
		return out;
	}
}

int tc_quit_app(int pid, int force) {
	@autoreleasepool {
		NSRunningApplication *app = [NSRunningApplication runningApplicationWithProcessIdentifier:(pid_t)pid];
		if (!app) {
			return 1;
		}
		BOOL ok = force ? [app forceTerminate] : [app terminate];
		return ok ? 0 : 2;
	}
}

char* tc_app_icon_png(const char* path, int size, int* outLen) {
	@autoreleasepool {
		if (!path || size <= 0) {
			return NULL;
		}
		NSString *appPath = [NSString stringWithUTF8String:path];
		if (!appPath) {
			return NULL;
		}
		NSImage *icon = [[NSWorkspace sharedWorkspace] iconForFile:appPath];
		if (!icon) {
			return NULL;
		}
		NSBitmapImageRep *rep = [[NSBitmapImageRep alloc]
			initWithBitmapDataPlanes:NULL
			pixelsWide:size
			pixelsHigh:size
			bitsPerSample:8
			samplesPerPixel:4
			hasAlpha:YES
			isPlanar:NO
			colorSpaceName:NSDeviceRGBColorSpace
			bytesPerRow:0
			bitsPerPixel:0];
		if (!rep) {
			return NULL;
		}
		[NSGraphicsContext saveGraphicsState];
		NSGraphicsContext *ctx = [NSGraphicsContext graphicsContextWithBitmapImageRep:rep];
		if (!ctx) {
			[NSGraphicsContext restoreGraphicsState];
			[rep release];
			return NULL;
		}
		[NSGraphicsContext setCurrentContext:ctx];
		[icon drawInRect:NSMakeRect(0, 0, size, size)
			fromRect:NSZeroRect
			operation:NSCompositingOperationSourceOver
			fraction:1.0];
		[ctx flushGraphics];
		[NSGraphicsContext restoreGraphicsState];
		NSData *png = [rep representationUsingType:NSBitmapImageFileTypePNG properties:@{}];
		[rep release];
		if (!png || png.length == 0) {
			return NULL;
		}
		char *out = malloc(png.length);
		if (!out) {
			return NULL;
		}
		memcpy(out, png.bytes, png.length);
		if (outLen) {
			*outLen = (int)png.length;
		}
		return out;
	}
}
