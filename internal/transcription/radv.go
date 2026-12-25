//go:build crispasr && linux && amd64 && cgo

package transcription

/*
#cgo LDFLAGS: -ldl
#define VK_NO_PROTOTYPES
#include <vulkan/vulkan_core.h>
#include <dlfcn.h>
#include <string.h>

// A desktop Ryzen has a Radeon with two compute units, which is no match for its cores.
#define MIN_UNITS 8

// probe_radv finds the largest Radeon. It returns its Vulkan index, or -1.
static int probe_radv(char *name) {
	int best = -1;
	void *loader = dlopen("libvulkan.so.1", RTLD_NOW | RTLD_LOCAL);
	if (!loader) return best;
	PFN_vkCreateInstance create = dlsym(loader, "vkCreateInstance");
	PFN_vkDestroyInstance destroy = dlsym(loader, "vkDestroyInstance");
	PFN_vkEnumeratePhysicalDevices enumerate = dlsym(loader, "vkEnumeratePhysicalDevices");
	PFN_vkGetPhysicalDeviceProperties2 properties = dlsym(loader, "vkGetPhysicalDeviceProperties2");
	if (!create || !destroy || !enumerate || !properties) goto unload;

	VkApplicationInfo app = { .sType = VK_STRUCTURE_TYPE_APPLICATION_INFO, .apiVersion = VK_API_VERSION_1_2 };
	VkInstanceCreateInfo info = { .sType = VK_STRUCTURE_TYPE_INSTANCE_CREATE_INFO, .pApplicationInfo = &app };
	VkInstance instance;
	if (create(&info, NULL, &instance) != VK_SUCCESS) goto unload;

	VkPhysicalDevice devices[16];
	uint32_t count = 16, most = MIN_UNITS - 1;
	if (enumerate(instance, &count, devices) < 0) count = 0;
	for (uint32_t i = 0; i < count; i++) {
		VkPhysicalDeviceShaderCorePropertiesAMD core = { .sType = VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_SHADER_CORE_PROPERTIES_AMD };
		VkPhysicalDeviceDriverProperties driver = { .sType = VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_DRIVER_PROPERTIES, .pNext = &core };
		VkPhysicalDeviceProperties2 props = { .sType = VK_STRUCTURE_TYPE_PHYSICAL_DEVICE_PROPERTIES_2, .pNext = &driver };
		properties(devices[i], &props);
		uint32_t units = core.shaderEngineCount * core.shaderArraysPerEngineCount * core.computeUnitsPerShaderArray;
		if (props.properties.apiVersion < VK_API_VERSION_1_2 || driver.driverID != VK_DRIVER_ID_MESA_RADV || units <= most) continue;
		most = units;
		best = i;
		memcpy(name, props.properties.deviceName, VK_MAX_PHYSICAL_DEVICE_NAME_SIZE);
	}
	destroy(instance, NULL);
unload:
	dlclose(loader);
	return best;
}
*/
import "C"

import (
	"context"
	"fmt"
	"os"
	"strings"
)

// GPU returns the Vulkan index and the name of the Radeon for recognition, or nothing.
func GPU(ctx context.Context) string {
	if _, disabled := os.LookupEnv("GGML_DISABLE_VULKAN"); disabled {
		return ""
	}
	cmd, err := Command(ctx, "", "gpu")
	if err != nil {
		return ""
	}
	device, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(device))
}

// ProbeGPU runs in the headless recogniser, never in the editor.
func ProbeGPU() string {
	var name [C.VK_MAX_PHYSICAL_DEVICE_NAME_SIZE + 1]C.char
	index := C.probe_radv(&name[0])
	if index < 0 {
		return ""
	}
	return fmt.Sprintf("%d %s", index, C.GoString(&name[0]))
}
