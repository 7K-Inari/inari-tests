import { API_BASE, DEV_ADMIN, KC_REALM, KC_URL, PERSONA_PASSWORDS, TENANT_SLUG } from "./env";

async function passwordToken(username: string, password: string): Promise<{ accessToken: string; subject: string }> {
  const response = await fetch(`${KC_URL}/realms/${KC_REALM}/protocol/openid-connect/token`, {
    method: "POST",
    headers: { "content-type": "application/x-www-form-urlencoded" },
    body: new URLSearchParams({
      grant_type: "password",
      client_id: "inari-server",
      username,
      password,
      scope: "openid organization:*",
    }),
  });
  if (!response.ok) throw new Error(`token request for ${username} failed with HTTP ${response.status}`);
  const body = (await response.json()) as { access_token?: string };
  if (!body.access_token) throw new Error(`token response for ${username} omitted access_token`);
  const parts = body.access_token.split(".");
  if (parts.length !== 3) throw new Error(`token for ${username} is not a JWT`);
  const claims = JSON.parse(Buffer.from(parts[1], "base64url").toString("utf8")) as { sub?: string };
  if (!claims.sub) throw new Error(`token for ${username} omitted subject`);
  return { accessToken: body.access_token, subject: claims.sub };
}

export async function adminToken(): Promise<string> {
  return (await passwordToken(DEV_ADMIN.username, DEV_ADMIN.password)).accessToken;
}

export async function memberSubject(): Promise<string> {
  return (await passwordToken("e2e-member", PERSONA_PASSWORDS["e2e-member"])).subject;
}

export async function liveOrganization(token: string): Promise<{ id: string; slug: string }> {
  const response = await fetch(`${API_BASE}/tenants/${TENANT_SLUG}`, {
    headers: { authorization: `Bearer ${token}` },
  });
  if (!response.ok) throw new Error(`tenant lookup failed with HTTP ${response.status}`);
  const body = (await response.json()) as { organization?: { id?: string; slug?: string } };
  if (!body.organization?.id || !body.organization.slug) throw new Error("tenant response omitted organization identity");
  return { id: body.organization.id, slug: body.organization.slug };
}
