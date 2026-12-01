import AccessBar from "./_product/AccessBar";
import "./_product/product.css";
import "./globals.css";
import Nav from "./components/nav";
import type { ReactNode } from "react";

export const metadata = {
  title: "Atlas — deployment control plane",
  description: "Self-hosted deployment control plane: node fleet, digests, readiness-gated releases.",
};

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en">
      <body>
        <a className="skip" href="#main">Skip to content</a>
        <div className="shell">
          <aside className="side">
            <div className="brand"><span className="dot" aria-hidden="true" />Atlas</div>
            <Nav />
          </aside>
          <main id="main" className="main"><AccessBar />{children}</main>
        </div>
      </body>
    </html>
  );
}
