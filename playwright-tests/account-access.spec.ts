import { expect, test } from "@playwright/test";

// WGA has no visitor accounts, so the PocketBase API must refuse to create or
// sign in to one.
test("visitors cannot create or sign in to an account", async ({ request }) => {
  const email = `visitor-${Date.now()}@example.com`;
  const password = "synthetic-password";
  const users = "/api/collections/users";

  const created = await request.post(`${users}/records`, {
    data: { email, password, passwordConfirm: password },
  });
  expect(created.status()).toBe(403);

  const uploaded = await request.post(`${users}/records`, {
    multipart: {
      email,
      password,
      passwordConfirm: password,
      avatar: {
        name: "avatar.gif",
        mimeType: "image/gif",
        buffer: Buffer.from("GIF89a"),
      },
    },
  });
  expect(uploaded.status()).toBe(403);

  const signedIn = await request.post(`${users}/auth-with-password`, {
    data: { identity: email, password },
  });
  expect(signedIn.status()).toBe(403);

  const oneTimePassword = await request.post(`${users}/request-otp`, {
    data: { email },
  });
  expect(oneTimePassword.status()).toBe(403);

  const passwordReset = await request.post(`${users}/request-password-reset`, {
    data: { email },
  });
  expect(passwordReset.status()).toBe(400);

  const methods = await (await request.get(`${users}/auth-methods`)).json();
  expect(methods.password.enabled).toBe(false);
  expect(methods.oauth2.enabled).toBe(false);
  expect(methods.otp.enabled).toBe(false);
});

test("the superuser dashboard stays available", async ({ request }) => {
  expect((await request.get("/_/")).status()).toBe(200);
});
