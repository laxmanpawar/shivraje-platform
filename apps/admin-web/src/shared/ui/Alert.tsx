export function Alert({ tone = "danger", children }: { tone?: "danger" | "ok"; children?: string }) {
  if (!children) return null;
  return <div className={`alert alert-${tone}`} role="alert">{children}</div>;
}
