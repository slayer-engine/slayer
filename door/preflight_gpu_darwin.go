//go:build darwin

package door

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Metal -framework Foundation
#include <Metal/Metal.h>
#include <stdlib.h>
#include <string.h>

static char *slayer_device_name(void) {
	@autoreleasepool {
		id<MTLDevice> device = MTLCreateSystemDefaultDevice();
		return device ? strdup(device.name.UTF8String) : NULL;
	}
}
*/
import "C"

import "unsafe"

type localGPU struct{}

// DeviceName returns the Metal device name when the platform makes one available.
func (localGPU) DeviceName() (string, bool) {
	name := C.slayer_device_name()
	if name == nil {
		return "", false
	}
	defer C.free(unsafe.Pointer(name))
	return C.GoString(name), true
}
