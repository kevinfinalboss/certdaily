import Link from "next/link";

export function BrandMark({ className = "brand-mark" }: { className?: string }) {
  return (
    <svg className={className} viewBox="0 0 64 64" aria-hidden="true" focusable="false">
      <rect className="bm-bg" width="64" height="64" rx="15" />
      <path className="bm-c" d="M37.98 27A13.5 13.5 0 1 0 37.98 37L28.76 37A6 6 0 1 1 28.76 27Z" />
      <rect className="bm-cur" x="40.05" y="39.5" width="12" height="6" />
    </svg>
  );
}

export function Brand({ href, withName = true }: { href: string; withName?: boolean }) {
  return (
    <Link className="brand" href={href} aria-label="CertDaily">
      <BrandMark />
      {withName && "CertDaily"}
    </Link>
  );
}
