//go:build radv && linux && amd64 && cgo

package transcription

/*
#cgo LDFLAGS: -ldl
#define VK_NO_PROTOTYPES
#include <vulkan/vulkan_core.h>
#include <dlfcn.h>
#include <string.h>

static void probe_radv(char *name) {
	void *loader = dlopen("libvulkan.so.1", RTLD_NOW | RTLD_LOCAL);
	if (!loader) return;
	PFN_vkCreateInstance create = dlsym(loader, "vkCreateInstance");
	PFN_vkDestroyInstance destroy = dlsym(loader, "vkDestroyInstance");
	PFN_vkEnumeratePhysicalDevices enumerate = dlsym(loader, "vkEnumeratePhysicalDevices");
	PFN_vkGetPhysicalDeviceProperties2 properties = dlsym(loader, "vkGetPhysicalDeviceProperties2");
	if (!create || !destroy || !enumerate || !properties) goto unload;

	VkApplicationInfo app = { .sType = VK_STRUCTURE_TYPE_APPLICATION_INFO, .apiVersion = VK_API_VERSION_1_2 };
	VkInstanceCreateInfo info = { .sType = VK_STRUCTURE_TYPE_INSTANCE_CREATE_INFO, .pApplicationInfo = &app };
	VkInstance instance;
	if (create(&info, NULL, &instance) != VK_SUCCESS) goto unload;

	// With capacity one, VK_INCOMPLETE means that selection is ambiguous.
	uint32_t count = 1;
	VkPhysicalDevice device;
	if (enumerate(instance, &count, &device) == VK_SUCCESS && count == 1) {
		VkPhysicalDeviceDriverProperties driver = { .sType = VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_DRIVER_PROPERTIES };
		VkPhysicalDeviceProperties2 props = { .sType = VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_PROPERTIES_2, .pNext = &driver };
		properties(device, &props);
		if (props.properties.apiVersion >= VK_API_VERSION_1_2 && driver.driverID == VK_DRIVER_ID_MESA_RADV)
			memcpy(name, props.properties.deviceName, VK_MAX_PHYSICAL_DEVICE_NAME_SIZE);
	}
	destroy(instance, NULL);
unload:
	dlclose(loader);
}
*/
import "C"

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// GPU restricts only the probe and accelerated recognition to the Radeon driver.
func GPU(ctx context.Context) string {
	if _, disabled := os.LookupEnv("GGML_DISABLE_VULKAN"); disabled {
		return ""
	}
	if files, set := os.LookupEnv("VK_DRIVER_FILES"); set && !slices.Contains(filepath.SplitList(files), radeonICD) {
		return ""
	}
	driver, err := os.Open(radeonICD)
	if err != nil {
		return ""
	}
	driver.Close()
	cmd, err := Command(ctx, "", "gpu")
	if err != nil {
		return ""
	}
	name, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(name))
}

// ProbeGPU runs in the headless recogniser, never in the editor.
func ProbeGPU() string {
	var name [C.VK_MAX_PHYSICAL_DEVICE_NAME_SIZE + 1]C.char
	C.probe_radv(&name[0])
	return C.GoString(&name[0])
}
