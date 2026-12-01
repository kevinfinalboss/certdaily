import { useId } from "react";
import type { Locale } from "@/i18n/config";

/** Flags drawn as SVG: Windows does not render flag emoji. English uses the US flag. */
export function Flag({ locale, className = "lang-flag" }: { locale: Locale; className?: string }) {
  const id = useId();
  return (
    <svg className={className} viewBox="0 0 30 20" aria-hidden="true" focusable="false">
      <clipPath id={`${id}-r`}>
        <rect width="30" height="20" rx="4" />
      </clipPath>
      <g clipPath={`url(#${id}-r)`}>{locale === "pt-br" ? <Brazil id={id} /> : <UnitedStates />}</g>
    </svg>
  );
}

function UnitedStates() {
  const stripe = 20 / 13;
  const stars = [];
  for (let row = 0; row < 4; row++) {
    for (let col = 0; col < 5; col++) {
      stars.push(<circle key={`${row}-${col}`} cx={1.6 + col * 2.2 + (row % 2) * 1.1} cy={1.6 + row * 2.4} r={0.55} fill="#fff" />);
    }
  }
  return (
    <>
      <rect width="30" height="20" fill="#fff" />
      {Array.from({ length: 7 }, (_, i) => (
        <rect key={i} y={i * 2 * stripe} width="30" height={stripe} fill="#D22F27" />
      ))}
      <rect width="13" height={stripe * 7} fill="#1E3A8A" />
      {stars}
    </>
  );
}

function Brazil({ id }: { id: string }) {
  return (
    <>
      <rect width="30" height="20" fill="#009B3A" />
      <path d="M15 2.2 27.4 10 15 17.8 2.6 10Z" fill="#FEDF00" />
      <clipPath id={`${id}-c`}>
        <circle cx="15" cy="10" r="4.7" />
      </clipPath>
      <circle cx="15" cy="10" r="4.7" fill="#002776" />
      <path d="M9.8 9.2C13 8.2 17.6 8.6 20.4 10.9" fill="none" stroke="#fff" strokeWidth="1.1" clipPath={`url(#${id}-c)`} />
    </>
  );
}
