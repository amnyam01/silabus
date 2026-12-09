import { cookies } from "next/headers";

type AuthLinks = {
  login: string;
  register: string | null;
  logout: string;
};

type AuthState =
  | { status: "guest" | "authenticated"; links: AuthLinks }
  | { status: "unavailable" };

export async function getAuthState(): Promise<AuthState> {
  const cookieStore = await cookies();
  const url = process.env.API_PUBLIC_URL;
  if (!url || !URL.canParse(url)) return { status: "unavailable" };

  const api = new URL(url);
  if (!["http:", "https:"].includes(api.protocol) || api.username || api.password) {
    return { status: "unavailable" };
  }

  const links = {
    login: new URL("/login", api).href,
    register: process.env.AUTH_REGISTRATION_ENABLED === "false" ? null : new URL("/register", api).href,
    logout: new URL("/logout", api).href,
  };
  const cookieName = api.protocol === "https:" ? "__Host-silabus_session" : "silabus_session";
  const token = cookieStore.get(cookieName)?.value;
  if (!token || !/^[A-Za-z0-9_-]{43}$/.test(token)) return { status: "guest", links };

  try {
    const response = await fetch(new URL("/auth/me", process.env.API_INTERNAL_URL ?? api), {
      cache: "no-store",
      headers: { Cookie: `${cookieName}=${token}` },
      redirect: "error",
      signal: AbortSignal.timeout(5000),
    });
    await response.body?.cancel();
    if (response.ok) return { status: "authenticated", links };
    if (response.status === 401) return { status: "guest", links };
  } catch {
    return { status: "unavailable" };
  }

  return { status: "unavailable" };
}
