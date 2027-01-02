// @vitest-environment jsdom
/**
 * The shared account overlay through the real app, against a fake server:
 * signing up, in and out, the profile, the emailed links, and keys typed in
 * the form never reaching the test.
 */
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { Provider } from "react-redux";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { memoryPreferences } from "@myx/shell";
import App from "../App";
import { makeStore } from "../../store/store";
import { stubApi, type FakeRequest } from "./fakeApi";

const USER = {
  id: "1",
  username: "Iks",
  name: "",
  email: "iks@myx.example",
  emailVerified: false,
};
const PASSWORD = "correct horse battery";

/** One account that already exists; remembers who is signed in. */
function fakeServer({ signedIn = false } = {}) {
  let user = { ...USER };
  let current = signedIn;
  const fail = (status: number, code: string) => ({
    status,
    body: { code, message: "for logs" },
  });
  const requests = stubApi(({ method, path, body }: FakeRequest) => {
    switch (path) {
      case "/me":
        if (method === "PATCH") {
          if (body.username === "Ada") return fail(409, "username-taken");
          user = { ...user, ...body };
        }
        return current ? { status: 200, body: user } : fail(401, "unauthenticated");
      case "/me/preferences":
        return { status: 200, body: { entries: {} } };
      case "/typing/sessions":
        return { status: 200, body: { items: [], next: null } };
      case "/auth/sign-in":
        if (body.password !== PASSWORD) return fail(401, "invalid-credentials");
        current = true;
        return { status: 200, body: user };
      case "/auth/sign-up":
        current = true;
        return { status: 201, body: user };
      case "/me/delete":
        if (body.password !== PASSWORD) return fail(403, "wrong-password");
        current = false;
        return { status: 204 };
      case "/auth/sign-out":
        current = false;
        return { status: 204 };
      case "/auth/verify-email":
        if (body.token !== "GOODTOKEN") return fail(422, "invalid-token");
        user = { ...user, emailVerified: true };
        return { status: 204 };
      case "/auth/password-reset/confirm":
        current = false;
        return { status: 204 };
      default:
        return { status: 202 };
    }
  });
  return { requests, sent: (path: string) => requests.filter((r) => r.path === path) };
}

beforeEach(() => {
  window.matchMedia ??= ((query: string) => ({
    matches: false,
    media: query,
    addEventListener: () => {},
    removeEventListener: () => {},
  })) as unknown as typeof window.matchMedia;
  globalThis.ResizeObserver ??= class {
    observe() {}
    unobserve() {}
    disconnect() {}
  } as unknown as typeof ResizeObserver;
  HTMLDialogElement.prototype.showModal ??= function (this: HTMLDialogElement) {
    this.setAttribute("open", "");
  };
  HTMLDialogElement.prototype.close ??= function (this: HTMLDialogElement) {
    this.removeAttribute("open");
  };
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

function renderApp() {
  const store = makeStore(memoryPreferences());
  render(
    <Provider store={store}>
      <App />
    </Provider>,
  );
  return store;
}

const openAccount = () =>
  fireEvent.click(screen.getByRole("button", { name: "Account" }));
const dialog = (name: string) => screen.findByRole("dialog", { name });
const fill = (label: RegExp, value: string) =>
  fireEvent.change(screen.getByLabelText(label), { target: { value } });
const submit = (name: string) =>
  fireEvent.submit(screen.getByRole("button", { name }).closest("form")!);

describe("account overlay", () => {
  it("signs in after a wrong password, then out", async () => {
    const server = fakeServer();
    const store = renderApp();
    openAccount();
    await dialog("Sign in");
    fill(/Email/, USER.email);
    fill(/Password/, "wrong password");
    submit("Sign in");
    expect((await screen.findByRole("alert")).textContent).toBe(
      "Wrong email or password.",
    );

    fill(/Password/, PASSWORD);
    submit("Sign in");
    await waitFor(() => expect(store.getState().shell.account.open).toBe(false));
    expect(server.sent("/auth/sign-in").at(-1)).toMatchObject({
      method: "POST",
      csrf: "1",
      body: { email: USER.email, password: PASSWORD },
    });

    await waitFor(() =>
      expect(screen.getByRole("button", { name: "Account" }).title).toBe("Iks"),
    );
    openAccount();
    const account = await dialog("Account");
    expect(within(account).getByText(USER.email)).toBeTruthy();
    fireEvent.click(within(account).getByRole("button", { name: "Sign out" }));
    await dialog("Sign in");
  });

  it("shows the new account after signing up", async () => {
    const server = fakeServer();
    renderApp();
    openAccount();
    fireEvent.click(await screen.findByRole("button", { name: "Create an account" }));
    await dialog("Create an account");
    fill(/Username/, "Iks");
    fill(/Email/, USER.email);
    fill(/Password/, PASSWORD);
    submit("Create account");
    const account = await dialog("Account");
    expect(server.sent("/auth/sign-up")[0].body).toEqual({
      username: "Iks",
      email: USER.email,
      password: PASSWORD,
    });
    fireEvent.click(within(account).getByRole("button", { name: "Send a new link" }));
    await within(account).findByText("A new link is on its way.");
  });

  it("leads to the privacy page, as the footer does", async () => {
    fakeServer();
    renderApp();
    const pages = () =>
      screen.getAllByRole("link", { name: "Privacy" }).map((link) => link.getAttribute("href"));
    expect(pages()).toEqual(["/privacy/"]);
    openAccount();
    await dialog("Sign in");
    expect(pages()).toEqual(["/privacy/", "/privacy/"]);
  });

  it("stays signed in after a reload", async () => {
    fakeServer({ signedIn: true });
    renderApp();
    await waitFor(() =>
      expect(screen.getByRole("button", { name: "Account" }).title).toBe("Iks"),
    );
  });

  it("changes the username and adds a name", async () => {
    const server = fakeServer({ signedIn: true });
    renderApp();
    openAccount();
    const edit = async () =>
      fireEvent.click(await screen.findByRole("button", { name: "Edit profile" }));
    await edit();
    await dialog("Edit profile");
    const valueOf = (label: RegExp) =>
      (screen.getByLabelText(label) as HTMLInputElement).value;
    expect([valueOf(/^Username/), valueOf(/^Name/)]).toEqual(["Iks", ""]);

    fill(/^Username/, "Ada");
    fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
    await dialog("Account");
    await edit();
    expect(valueOf(/^Username/)).toBe("Iks");

    fill(/^Username/, "Ada");
    submit("Save");
    expect((await screen.findByRole("alert")).textContent).toBe(
      "This username is taken. Try another.",
    );
    fill(/^Username/, "iks_2");
    fill(/^Name/, "Iks X.");
    submit("Save");
    const account = await dialog("Account");
    expect(within(account).getByText("iks_2")).toBeTruthy();
    expect(within(account).getByText("Iks X.")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Account" }).title).toBe("iks_2");
    expect(server.sent("/me").map(({ method, body }) => [method, body])).toEqual([
      ["GET", {}],
      ["PATCH", { username: "Ada", name: "" }],
      ["PATCH", { username: "iks_2", name: "Iks X." }],
    ]);
  });

  it("deletes the account, with the password", async () => {
    fakeServer({ signedIn: true });
    const run = (userId: string) =>
      localStorage.setItem(
        `myx:myxtype.pendingSession:${userId}`,
        JSON.stringify({ userId, session: { header: { id: userId, endTimestamp: 1 } } }),
      );
    const store = renderApp();
    await waitFor(() =>
      expect(screen.getByRole("button", { name: "Account" }).title).toBe("Iks"),
    );
    run(USER.id);
    run("2");
    openAccount();
    fireEvent.click(await screen.findByRole("button", { name: "Delete account" }));
    await dialog("Delete account");
    fill(/Password/, "wrong password");
    submit("Delete for good");
    expect((await screen.findByRole("alert")).textContent).toBe("That is not your password.");

    fill(/Password/, PASSWORD);
    submit("Delete for good");
    const signIn = await dialog("Sign in");
    expect(within(signIn).getByText("Your account is deleted.")).toBeTruthy();
    expect(store.getState().shell.account.open).toBe(true);
    // Their waiting runs go too, another user's stay.
    expect(Object.keys(localStorage).filter((key) => key.includes("pendingSession"))).toEqual([
      "myx:myxtype.pendingSession:2",
    ]);
    localStorage.clear();
  });

  it("confirms an email from its link and hides the token", async () => {
    fakeServer({ signedIn: true });
    window.history.replaceState(null, "", "/#verify-email=GOODTOKEN");
    renderApp();
    await dialog("Confirm your email");
    expect(window.location.hash).toBe("");
    submit("Confirm email");
    const account = await dialog("Account");
    expect(within(account).getByText("Email confirmed.")).toBeTruthy();
    await waitFor(() =>
      expect(within(account).queryByRole("button", { name: "Send a new link" })).toBeNull(),
    );
  });

  it("sets a new password from its link", async () => {
    const server = fakeServer({ signedIn: true });
    window.history.replaceState(null, "", "/#reset-password=RESETTOKEN");
    renderApp();
    await dialog("New password");
    fill(/Password/, PASSWORD);
    submit("Change password");
    await dialog("Sign in");
    expect(server.sent("/auth/password-reset/confirm")[0].body).toEqual({
      token: "RESETTOKEN",
      password: PASSWORD,
    });
  });

  it("keeps keys typed in the form out of the test", async () => {
    fakeServer();
    const store = renderApp();
    openAccount();
    const sheet = await dialog("Sign in");
    const key = store.getState().session.session.body.text?.[0] ?? "";
    // Not cancelled either, or the letter would never reach the field.
    expect(fireEvent.keyDown(screen.getByLabelText(/Email/), { key })).toBe(true);
    expect(store.getState().session.status).toBe("idle");

    fireEvent.click(within(sheet).getByRole("button", { name: "Close" }));
    fireEvent.keyDown(window, { key });
    expect(store.getState().session.status).toBe("running");
  });

  it("says so when the server cannot be reached", async () => {
    stubApi(() => {
      throw new TypeError("network down");
    });
    renderApp();
    openAccount();
    await dialog("Sign in");
    fill(/Email/, USER.email);
    fill(/Password/, PASSWORD);
    submit("Sign in");
    expect((await screen.findByRole("alert")).textContent).toMatch(/reach the server/);
  });
});
