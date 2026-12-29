import { vi } from "vitest";

export interface FakeRequest {
  method: string;
  /** The path under /v1. */
  path: string;
  query: URLSearchParams;
  /** Unpacked when it was sent gzipped. */
  body: Record<string, unknown>;
  csrf: string | null;
}

type Reply = { status: number; body?: unknown };

async function readBody({ body, headers }: RequestInit): Promise<string> {
  if (!body) return "{}";
  const { body: stream } = new Response(body);
  return new Headers(headers).get("Content-Encoding") === "gzip"
    ? new Response(stream!.pipeThrough(new DecompressionStream("gzip"))).text()
    : new Response(stream).text();
}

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
      const { pathname, searchParams } = new URL(url);
      const request: FakeRequest = {
        method: init.method ?? "GET",
        path: pathname.replace("/v1", ""),
        query: searchParams,
        body: init.body ? JSON.parse(await readBody(init)) : {},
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
