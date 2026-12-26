//go:build darwin && cgo

#import <Cocoa/Cocoa.h>
#import <stdlib.h>
#import <string.h>

static char* tc_strdup_ns(NSString *s) {
	if (!s) {
		return NULL;
	}
	return strdup([s UTF8String]);
}

char* tc_pb_snapshot_json(void) {
	@autoreleasepool {
		NSPasteboard *pb = [NSPasteboard generalPasteboard];
		NSArray<NSString *> *types = pb.types ?: @[];
		NSRunningApplication *front = [[NSWorkspace sharedWorkspace] frontmostApplication];
		BOOL hasText = ([pb availableTypeFromArray:@[NSPasteboardTypeString, @"public.utf8-plain-text", @"public.plain-text"]] != nil);
		BOOL hasImage = ([pb availableTypeFromArray:@[NSPasteboardTypePNG, NSPasteboardTypeTIFF]] != nil);
		NSDictionary *d = @{
			@"change_count": @([pb changeCount]),
			@"types": types,
			@"has_text": @(hasText),
			@"has_image": @(hasImage),
			@"source_app": front.localizedName ?: @"",
			@"source_bundle": front.bundleIdentifier ?: @"",
		};
		NSError *err = nil;
		NSData *data = [NSJSONSerialization dataWithJSONObject:d options:0 error:&err];
		if (!data) {
			return NULL;
		}
		NSString *s = [[NSString alloc] initWithData:data encoding:NSUTF8StringEncoding];
		if (!s) {
			return NULL;
		}
		char *out = tc_strdup_ns(s);
		[s release];
		return out;
	}
}

char* tc_pb_read_text(void) {
	@autoreleasepool {
		NSPasteboard *pb = [NSPasteboard generalPasteboard];
		NSString *s = [pb stringForType:NSPasteboardTypeString];
		if (!s) {
			return NULL;
		}
		return tc_strdup_ns(s);
	}
}

int tc_pb_write_text(const char* text) {
	@autoreleasepool {
		if (!text) {
			return 1;
		}
		NSPasteboard *pb = [NSPasteboard generalPasteboard];
		NSString *s = [NSString stringWithUTF8String:text];
		if (!s) {
			return 1;
		}
		[pb clearContents];
		return [pb setString:s forType:NSPasteboardTypeString] ? 0 : 1;
	}
}

int tc_pb_write_png(const unsigned char* data, long len) {
	@autoreleasepool {
		if (!data || len <= 0) {
			return 1;
		}
		NSData *d = [NSData dataWithBytes:data length:(NSUInteger)len];
		NSPasteboard *pb = [NSPasteboard generalPasteboard];
		[pb clearContents];
		return [pb setData:d forType:NSPasteboardTypePNG] ? 0 : 1;
	}
}

int tc_pb_read_png(unsigned char** out_data, long* out_len, int* out_width, int* out_height) {
	@autoreleasepool {
		if (out_data) *out_data = NULL;
		if (out_len) *out_len = 0;
		if (out_width) *out_width = 0;
		if (out_height) *out_height = 0;

		NSPasteboard *pb = [NSPasteboard generalPasteboard];
		NSBitmapImageRep *rep = nil;
		NSData *png = nil;
		NSData *pngData = [pb dataForType:NSPasteboardTypePNG];
		if (pngData) {
			rep = [NSBitmapImageRep imageRepWithData:pngData];
			if (rep) {
				// Keep the original PNG bytes; re-encoding through
				// NSBitmapImageRep rewrites the gAMA chunk and washes out
				// the colors in gamma-aware viewers.
				png = pngData;
			}
		}
		if (!rep) {
			NSData *tiff = [pb dataForType:NSPasteboardTypeTIFF];
			if (tiff) {
				rep = [NSBitmapImageRep imageRepWithData:tiff];
			}
		}
		NSBitmapImageRep *ownedRep = nil;
		if (!png && rep) {
			png = [rep representationUsingType:NSBitmapImageFileTypePNG properties:@{}];
			if (!png) return 2;
		} else if (!png) {
			NSImage *img = [[NSImage alloc] initWithPasteboard:pb];
			if (!img) return 1;
			NSSize size = img.size;
			if (size.width < 1 || size.height < 1) {
				[img release];
				return 1;
			}
			ownedRep = [[NSBitmapImageRep alloc] initWithBitmapDataPlanes:NULL
				pixelsWide:(NSInteger)size.width
				pixelsHigh:(NSInteger)size.height
				bitsPerSample:8
				samplesPerPixel:4
				hasAlpha:YES
				isPlanar:NO
				colorSpaceName:NSCalibratedRGBColorSpace
				bytesPerRow:0
				bitsPerPixel:0];
			if (!ownedRep) {
				[img release];
				return 2;
			}
			rep = ownedRep;
			[NSGraphicsContext saveGraphicsState];
			[NSGraphicsContext setCurrentContext:[NSGraphicsContext graphicsContextWithBitmapImageRep:rep]];
			[img drawInRect:NSMakeRect(0, 0, size.width, size.height)
				fromRect:NSZeroRect
				operation:NSCompositingOperationCopy
				fraction:1.0];
			[NSGraphicsContext restoreGraphicsState];
			[img release];
			png = [rep representationUsingType:NSBitmapImageFileTypePNG properties:@{}];
			if (!png) {
				[ownedRep release];
				return 2;
			}
		}

		if (out_width) *out_width = (int)rep.pixelsWide;
		if (out_height) *out_height = (int)rep.pixelsHigh;
		size_t len = [png length];
		unsigned char *buf = malloc(len ? len : 1);
		if (!buf) {
			if (ownedRep) [ownedRep release];
			return 2;
		}
		if (len) memcpy(buf, [png bytes], len);
		if (ownedRep) [ownedRep release];
		if (out_data) *out_data = buf;
		if (out_len) *out_len = (long)len;
		return 0;
	}
}

void tc_free_bytes(void* p) {
	free(p);
}
