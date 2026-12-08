//go:build darwin

package capture

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework WebKit
#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>

static WKWebView* findWebView(NSView *view) {
    if ([view isKindOfClass:[WKWebView class]]) {
        return (WKWebView*)view;
    }
    for (NSView *sub in [view subviews]) {
        WKWebView *found = findWebView(sub);
        if (found != nil) return found;
    }
    return nil;
}

int captureNSWindowPNG(void *nsWindowPtr, const char *outPath) {
    if (nsWindowPtr == NULL || outPath == NULL) return -1;
    NSWindow *win = (__bridge NSWindow*)nsWindowPtr;
    NSString *pathStr = [NSString stringWithUTF8String:outPath];
    __block int result = -2;
    dispatch_semaphore_t sem = dispatch_semaphore_create(0);

    dispatch_async(dispatch_get_main_queue(), ^{
        WKWebView *webView = findWebView([win contentView]);
        if (webView == nil) {
            result = -3;
            dispatch_semaphore_signal(sem);
            return;
        }
        [webView takeSnapshotWithConfiguration:nil completionHandler:^(NSImage * _Nullable snapshotImage, NSError * _Nullable error) {
            if (error != nil || snapshotImage == nil) {
                result = -4;
                dispatch_semaphore_signal(sem);
                return;
            }
            NSData *tiffData = [snapshotImage TIFFRepresentation];
            NSBitmapImageRep *rep = [NSBitmapImageRep imageRepWithData:tiffData];
            NSData *pngData = [rep representationUsingType:NSBitmapImageFileTypePNG properties:@{}];
            if ([pngData writeToFile:pathStr atomically:YES]) {
                result = 0;
            } else {
                result = -5;
            }
            dispatch_semaphore_signal(sem);
        }];
    });

    dispatch_semaphore_wait(sem, dispatch_time(DISPATCH_TIME_NOW, 10 * NSEC_PER_SEC));
    return result;
}
*/
import "C"
import (
	"fmt"
	"unsafe"
)

// CaptureWindowPNG captures the live WKWebView inside the given NSWindow pointer to outPath.
func CaptureWindowPNG(nativeWindow unsafe.Pointer, outPath string) error {
	cPath := C.CString(outPath)
	defer C.free(unsafe.Pointer(cPath))
	rc := C.captureNSWindowPNG(nativeWindow, cPath)
	if rc != 0 {
		return fmt.Errorf("captureNSWindowPNG failed with code %d", int(rc))
	}
	return nil
}
