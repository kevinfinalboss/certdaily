import { NextResponse, type NextRequest } from "next/server";
import { findLocale, hasLocale, localeCookie, matchLocale } from "@/i18n/config";

export function proxy(request: NextRequest) {
  const { pathname } = request.nextUrl;
  const [, first = "", ...rest] = pathname.split("/");
  if (hasLocale(first)) return;

  const canonical = findLocale(first);
  if (canonical) {
    request.nextUrl.pathname = `/${[canonical, ...rest].join("/")}`;
    return NextResponse.redirect(request.nextUrl, 308);
  }

  const saved = findLocale(request.cookies.get(localeCookie)?.value ?? "");
  const locale = saved ?? matchLocale(request.headers.get("accept-language"));
  request.nextUrl.pathname = `/${locale}${pathname === "/" ? "" : pathname}`;
  return NextResponse.redirect(request.nextUrl);
}

export const config = {
  matcher: ["/((?!api|_next|.*\\..*).*)"],
};
