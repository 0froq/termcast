//go:build darwin && cgo

#import <CoreServices/CoreServices.h>
#import <CoreFoundation/CoreFoundation.h>
#import <dispatch/dispatch.h>
#import <stdlib.h>

extern void goFSEventsChanged(void);

static FSEventStreamRef gStream = NULL;
static dispatch_queue_t gQueue = NULL;

static void tc_fsevents_cb(ConstFSEventStreamRef stream,
	void *info,
	size_t numEvents,
	void *eventPaths,
	const FSEventStreamEventFlags eventFlags[],
	const FSEventStreamEventId eventIds[]) {
	goFSEventsChanged();
}

int tc_start_watch(const char **paths, int count, double latency) {
	if (count <= 0 || !paths) {
		return 1;
	}
	if (gStream) {
		return 1;
	}
	CFMutableArrayRef arr = CFArrayCreateMutable(NULL, count, &kCFTypeArrayCallBacks);
	if (!arr) {
		return 2;
	}
	for (int i = 0; i < count; i++) {
		CFStringRef s = CFStringCreateWithCString(NULL, paths[i], kCFStringEncodingUTF8);
		if (!s) {
			CFRelease(arr);
			return 2;
		}
		CFArrayAppendValue(arr, s);
		CFRelease(s);
	}
	FSEventStreamContext ctx = {0, NULL, NULL, NULL, NULL};
	gStream = FSEventStreamCreate(NULL, &tc_fsevents_cb, &ctx, arr, kFSEventStreamEventIdSinceNow, latency,
		kFSEventStreamCreateFlagFileEvents | kFSEventStreamCreateFlagNoDefer);
	CFRelease(arr);
	if (!gStream) {
		return 2;
	}
	gQueue = dispatch_queue_create("dev.termcast.fsevents", DISPATCH_QUEUE_SERIAL);
	if (!gQueue) {
		FSEventStreamInvalidate(gStream);
		FSEventStreamRelease(gStream);
		gStream = NULL;
		return 2;
	}
	FSEventStreamSetDispatchQueue(gStream, gQueue);
	if (!FSEventStreamStart(gStream)) {
		FSEventStreamInvalidate(gStream);
		FSEventStreamRelease(gStream);
		gStream = NULL;
		return 2;
	}
	return 0;
}

void tc_stop_watch(void) {
	if (gStream) {
		FSEventStreamStop(gStream);
		FSEventStreamInvalidate(gStream);
		FSEventStreamRelease(gStream);
		gStream = NULL;
	}
	if (gQueue) {
		dispatch_release(gQueue);
		gQueue = NULL;
	}
}
