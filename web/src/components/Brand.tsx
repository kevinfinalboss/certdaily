import Link from "next/link";

export function Brand({ href, withName = true }: { href: string; withName?: boolean }) {
  return (
    <Link className="brand" href={href} aria-label="CertDaily">
      <span className="brand-mark" aria-hidden="true">
        c<i>_</i>
      </span>
      {withName && "CertDaily"}
    </Link>
  );
}
