// virtual:unkernel-kernel, which unkernel's page imports for its kernel and
// images (Vite's plugin writes it in unkernel's own build): here they are
// files next to the page, from dojo.json.
import { dojo } from "./state.ts";

export const kernelUrl: URL = dojo.kernel.up;
export const kernelSmpUrl: URL | null = dojo.kernel.smp;
export const glUrl: URL | null = dojo.kernel.gl;
export const vkShaderUrl: URL | null = dojo.kernel.vk;
export const distros = dojo.distros;
export const kernelFrom = `release ${dojo.config.tag}, served by the dojo`;
