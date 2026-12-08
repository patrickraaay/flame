import { createBrowserHost } from "@/platform/browserHost";
import { createDesktopHostClient } from "@/platform/desktopHost";
import { type ClientHost } from "@/platform/host";
export function createClientHost(): ClientHost {
  // MyGo injects its runtime before the page's scripts run. The runtime module is
  // imported only on this path: the same bundle also runs in a plain browser,
  // where its listeners would start without a host.
  if (!("mygo" in globalThis)) {
    return createBrowserHost();
  }
  return createDesktopHostClient({
    async call(method, ...args) {
      const { call } = await import("mygo-runtime");
      return call(method, ...args);
    },
    async on(event, listener) {
      const { on } = await import("mygo-runtime");
      return on(event, listener);
    },
  });
}
