import { apiFetch, clearToken, getToken, setToken } from "./client";

export interface DecodedUser {
  email: string;
}

export async function register(email: string, password: string): Promise<{ email: string }> {
  return apiFetch("/register", { method: "POST", body: JSON.stringify({ email, password }) });
}

export async function login(email: string, password: string): Promise<{ token: string }> {
  const result = await apiFetch<{ token: string }>("/login", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  });
  setToken(result.token);
  return result;
}

export function logout(): void {
  clearToken();
}

/** Decodes the JWT payload (base64url) client-side, mirroring the old AuthService. */
export function decodeUserFromToken(token: string | null): DecodedUser | null {
  if (!token) return null;
  try {
    const parts = token.split(".");
    if (parts.length !== 3) return null;
    const base64 = parts[1].replace(/-/g, "+").replace(/_/g, "/");
    const json = decodeURIComponent(
      atob(base64)
        .split("")
        .map((c) => "%" + ("00" + c.charCodeAt(0).toString(16)).slice(-2))
        .join(""),
    );
    const payload = JSON.parse(json) as Record<string, unknown>;
    if (typeof payload.email !== "string") return null;
    return { email: payload.email };
  } catch {
    return null;
  }
}

export function currentUser(): DecodedUser | null {
  return decodeUserFromToken(getToken());
}

export function isAuthenticated(): boolean {
  return getToken() !== null;
}
