"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

const NAV = [
  { href: "/setup", label: "Setup" },
  { href: "/", label: "Fleet" },
  { href: "/deployments", label: "Deployments" },
  { href: "/domains", label: "Domains" },
  { href: "/backups", label: "Backups" },
];

export default function Nav() {
  const path = usePathname();
  return (
    <nav className="nav" aria-label="Primary">
      {NAV.map((n) => (
        <Link key={n.href} href={n.href} aria-current={path === n.href ? "page" : undefined}>
          {n.label}
        </Link>
      ))}
    </nav>
  );
}
