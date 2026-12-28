import test from "node:test";
import assert from "node:assert/strict";
import { AuthClient, AuthError } from "../../js/index.js";

test("sign-in stores the session cookie for Node requests", async () => {
  const calls = [];
  const client = new AuthClient({ baseURL: "https://auth.example.test", fetchImpl: async (url, options) => {
    calls.push({ url, options });
    return calls.length === 1
      ? new Response('{"id":"u1"}', { status: 200, headers: { "content-type": "application/json", "set-cookie": "session=opaque; Path=/; HttpOnly; SameSite=Lax" } })
      : new Response('{"id":"u1","email":"a@example.test"}', { status: 200, headers: { "content-type": "application/json" } });
  } });
  await client.signIn("a@example.test", "long-password");
  const user = await client.me();
  assert.equal(user.email, "a@example.test");
  assert.equal(calls[0].url, "https://auth.example.test/v1/sign-in");
  assert.equal(calls[1].options.headers.Cookie, "session=opaque");
  assert.equal(calls[1].options.credentials, "include");
});

test("API errors retain status and payload", async () => {
  const client = new AuthClient({ baseURL: "https://auth.example.test", fetchImpl: async () => new Response('{"message":"authentication required"}', { status: 401 }) });
  await assert.rejects(client.me(), (error) => error instanceof AuthError && error.status === 401 && error.message === "authentication required");
});

test("fetch is not called as a method of the client", async () => {
  // Browsers throw "Illegal invocation" when the native fetch receives a foreign `this`.
  let receiver = "not called";
  const client = new AuthClient({ baseURL: "https://auth.example.test", fetchImpl: async function () {
    receiver = this;
    return new Response("{}", { status: 200 });
  } });
  await client.me();
  assert.equal(receiver, undefined);
});

test("invitation and transfer methods call the documented endpoints", async () => {
  const calls = [];
  const client = new AuthClient({ baseURL: "https://auth.example.test", fetchImpl: async (url, options) => {
    calls.push([options.method, url.replace("https://auth.example.test", ""), options.body && JSON.parse(options.body)]);
    return new Response("{}", { status: 200 });
  } });
  await client.transferOrganization("o/1", "u1", "secret");
  await client.listOrganizationInvitations("o1");
  await client.cancelInvitation("o1", "u1");
  await client.listInvitations();
  await client.acceptInvitation("o1");
  await client.declineInvitation("o1");
  assert.deepEqual(calls, [
    ["POST", "/v1/organizations/o%2F1/transfer", { user_id: "u1", password: "secret" }],
    ["GET", "/v1/organizations/o1/invitations", undefined],
    ["DELETE", "/v1/organizations/o1/invitations/u1", undefined],
    ["GET", "/v1/invitations", undefined],
    ["POST", "/v1/invitations/o1/accept", {}],
    ["DELETE", "/v1/invitations/o1", undefined],
  ]);
});
