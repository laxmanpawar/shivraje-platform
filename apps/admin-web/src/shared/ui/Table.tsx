import { Children, type ReactNode } from "react";

export function Table({
  headers,
  children,
  empty = "Nothing to show yet.",
}: {
  headers: ReactNode[];
  children: ReactNode;
  empty?: string;
}) {
  const hasRows = Children.count(children) > 0;
  return (
    <div className="table-wrap">
      <table className="data-table">
        <thead>
          <tr>
            {headers.map((h, i) => (
              <th key={i}>{h}</th>
            ))}
          </tr>
        </thead>
        <tbody>
          {hasRows ? (
            children
          ) : (
            <tr>
              <td className="empty" colSpan={headers.length}>
                {empty}
              </td>
            </tr>
          )}
        </tbody>
      </table>
    </div>
  );
}
