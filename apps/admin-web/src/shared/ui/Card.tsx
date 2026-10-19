import type { ReactNode } from "react";

export function Card({ title, children, className = "" }: { title?: string; children: ReactNode; className?: string }) {
  return (
    <section className={`card ${className}`}>
      <div className="card-body">
        {title ? <h3 className="card-title">{title}</h3> : null}
        {children}
      </div>
    </section>
  );
}
