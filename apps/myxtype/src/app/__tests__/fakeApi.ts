import { vi } from "vitest";

export interface FakeRequest {
  method: string;
  /** The path under /v1. */
  path: string;
  body: Record<string, unknown>;
  csrf: string | null;
}

type Reply = { status: number; body?: unknown };

/**
 * Stands in for the server. `answer` gets each request; by default everyone
 * is signed out. Request is replaced too: Node's refuses jsdom's AbortSignal.
 */
export function stubApi(
  answer: (request: FakeRequest) => Reply = () => ({ status: 401 }),
) {
  const requests: FakeRequest[] = [];
  vi.stubGlobal(
    "Request",
    class {
      url: string;
      init: RequestInit;
      constructor(url: string, init: RequestInit) {
        this.url = url;
        this.init = init;
      }
      clone() {
        return this;
      }
    },
  );
  vi.stubGlobal(
    "fetch",
    async ({ url, init }: { url: string; init: RequestInit }) => {
      const request: FakeRequest = {
        method: init.method ?? "GET",
        path: new URL(url).pathname.replace("/v1", ""),
        body: init.body ? JSON.parse(String(init.body)) : {},
        csrf: new Headers(init.headers).get("X-MyX-CSRF"),
      };
      requests.push(request);
      const { status, body } = answer(request);
      return new Response(body === undefined ? null : JSON.stringify(body), {
        status,
      });
    },
  );
  return requests;
}
