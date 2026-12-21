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
