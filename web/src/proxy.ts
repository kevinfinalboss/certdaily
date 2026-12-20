import { NextResponse, type NextRequest } from "next/server";
import { findLocale, hasLocale, localeCookie, matchLocale } from "@/i18n/config";

/**
 * A personal install (AUTH_MODE=single, the default) has no landing page and
 * no sign-in, so both go straight to the app. Set the same AUTH_MODE as the API.
 */
const single = (process.env.AUTH_MODE ?? "single") === "single";

function redirect(request: NextRequest, pathname: string, status?: number) {
  request.nextUrl.pathname = pathname;
  return NextResponse.redirect(request.nextUrl, status);
}

export function proxy(request: NextRequest) {
  const { pathname } = request.nextUrl;
  const [, first = "", ...rest] = pathname.split("/");
  if (hasLocale(first)) {
    const page = rest[0] ?? "";
    if (single && (page === "" || page === "login")) return redirect(request, `/${first}/learn`);
    return;
  }

  const canonical = findLocale(first);
  if (canonical) return redirect(request, `/${[canonical, ...rest].join("/")}`, 308);

  const saved = findLocale(request.cookies.get(localeCookie)?.value ?? "");
  const locale = saved ?? matchLocale(request.headers.get("accept-language"));
  if (pathname === "/") return redirect(request, single ? `/${locale}/learn` : `/${locale}`);
  return redirect(request, `/${locale}${pathname}`);
}

export const config = {
  matcher: ["/((?!api|_next|.*\\..*).*)"],
};
