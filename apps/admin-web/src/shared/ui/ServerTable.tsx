import { useEffect, useLayoutEffect, useRef, useState, type JSX, type ReactNode } from "react";
import DataTable from "datatables.net-react";
import type { DataTableRef, DataTableSlots } from "datatables.net-react";
import DT from "datatables.net-dt";
import "datatables.net-dt/css/dataTables.dataTables.css";
import type { TablePage, TableQuery } from "../api/types";

DataTable.use(DT);

export type ServerColumn<T> = {
  data: string;
  name: string;
  title: string;
  orderable?: boolean;
  searchable?: boolean;
  className?: string;
  slot?: (row: T) => JSX.Element;
};

type AjaxRequest = {
  draw: number;
  start: number;
  length: number;
  search: { value: string };
  order: Array<{ column: number; dir: "asc" | "desc" }>;
  columns: Array<{ data: string; name: string; searchable: boolean; search: { value: string } }>;
};

type RowWithId = { id: string };

export function ServerTable<T extends RowWithId>({
  columns,
  fetchPage,
  extra,
  reloadToken = 0,
  onError,
  toolbar,
  selectable = true,
  defaultOrder,
}: {
  columns: Array<ServerColumn<T>>;
  fetchPage: (query: TableQuery) => Promise<TablePage<T>>;
  extra?: Pick<TableQuery, "status" | "startDate" | "endDate">;
  reloadToken?: number;
  onError?: (message: string) => void;
  toolbar?: (ctx: { selected: string[]; clear: () => void }) => ReactNode;
  selectable?: boolean;
  defaultOrder?: { name: string; dir: "asc" | "desc" };
}) {
  const ref = useRef<DataTableRef>(null);
  const rootRef = useRef<HTMLDivElement>(null);
  const toolbarRef = useRef<HTMLDivElement>(null);
  const fetchRef = useRef(fetchPage);
  const extraRef = useRef(extra);
  const selectedRef = useRef(new Set<string>());
  const [selected, setSelected] = useState<string[]>([]);
  fetchRef.current = fetchPage;
  extraRef.current = extra;

  function publish(next: Set<string>) {
    selectedRef.current = next;
    setSelected([...next]);
  }

  function clear() {
    publish(new Set());
    rootRef.current?.querySelectorAll<HTMLInputElement>(".row-check, .select-all").forEach((box) => {
      box.checked = false;
    });
  }

  useEffect(() => {
    ref.current?.dt()?.ajax.reload();
  }, [reloadToken, extra?.status, extra?.startDate, extra?.endDate]);

  function placeToolbar() {
    const search = rootRef.current?.querySelector(".dt-search");
    const bar = toolbarRef.current;
    if (!search || !bar) return;
    if (bar.previousElementSibling !== search) search.insertAdjacentElement("afterend", bar);
  }

  useLayoutEffect(() => {
    placeToolbar();
  });

  useEffect(() => {
    const root = rootRef.current;
    if (!root) return;
    function onChange(event: Event) {
      const target = event.target as HTMLInputElement;
      if (target.classList.contains("select-all")) {
        const next = new Set(selectedRef.current);
        root!.querySelectorAll<HTMLInputElement>(".row-check").forEach((box) => {
          box.checked = target.checked;
          if (target.checked) next.add(box.dataset.id || "");
          else next.delete(box.dataset.id || "");
        });
        next.delete("");
        publish(next);
        return;
      }
      if (!target.classList.contains("row-check")) return;
      const id = target.dataset.id || "";
      const next = new Set(selectedRef.current);
      if (target.checked) next.add(id);
      else next.delete(id);
      publish(next);
      const boxes = [...root!.querySelectorAll<HTMLInputElement>(".row-check")];
      const all = root!.querySelector<HTMLInputElement>(".select-all");
      if (all) all.checked = boxes.length > 0 && boxes.every((box) => box.checked);
    }
    root.addEventListener("change", onChange);
    return () => root.removeEventListener("change", onChange);
  }, []);

  const slots: DataTableSlots = {};
  for (const col of columns) {
    if (col.slot) slots[col.name] = (_data: unknown, row: T) => col.slot!(row);
  }

  const selectColumn = selectable
    ? [
        {
          data: null,
          name: "select",
          title: "",
          orderable: false,
          searchable: false,
          width: "42px",
          className: "dt-select",
          render: (_data: unknown, type: string, row: T) => {
            if (type !== "display") return "";
            const checked = selectedRef.current.has(row.id) ? "checked" : "";
            return `<input type="checkbox" class="row-check" data-id="${row.id}" ${checked} aria-label="Select row" />`;
          },
        },
      ]
    : [];
  const tableColumns = [
    ...selectColumn,
    ...columns.map((col) => ({
      data: col.data,
      name: col.name,
      title: col.title,
      orderable: col.orderable !== false,
      searchable: col.searchable !== false,
      className: [
        col.name === "actions" || col.name === "ledger" ? "dt-actions-col" : "",
        col.className ?? "",
      ].filter(Boolean).join(" "),
    })),
  ];

  const orderIndex = defaultOrder ? tableColumns.findIndex((col) => col.name === defaultOrder.name) : -1;
  const initialOrder = orderIndex >= 0 && defaultOrder ? [[orderIndex, defaultOrder.dir]] : [];

  return (
    <div className="dt-card" ref={rootRef}>
      <DataTable
        ref={ref}
        className="display"
        slots={slots}
        columns={tableColumns}
        options={{
          serverSide: true,
          processing: true,
          searching: true,
          ordering: true,
          paging: true,
          pageLength: 10,
          lengthMenu: [10, 25, 50, 100],
          order: initialOrder,
          autoWidth: false,
          ajax: (raw: object, callback: (payload: object) => void) => {
            const data = raw as AjaxRequest;
            const order = data.order?.[0];
            const sortCol = order ? data.columns[order.column] : undefined;
            const columnFilters: Record<string, string> = {};
            for (const col of data.columns ?? []) {
              const value = col.search?.value?.trim();
              if (value && col.name && col.name !== "select") columnFilters[col.name] = value;
            }
            const query: TableQuery = {
              q: data.search?.value?.trim() || undefined,
              page: Math.floor((data.start ?? 0) / (data.length || 10)) + 1,
              pageSize: data.length || 10,
              sort: sortCol && sortCol.name !== "select" ? sortCol.name : undefined,
              order: order?.dir,
              status: extraRef.current?.status || undefined,
              startDate: extraRef.current?.startDate || undefined,
              endDate: extraRef.current?.endDate || undefined,
              columns: columnFilters,
            };
            fetchRef.current(query)
              .then((page) => {
                callback({
                  draw: data.draw,
                  recordsTotal: page.totalAll,
                  recordsFiltered: page.total,
                  data: page.rows,
                });
              })
              .catch((err: Error) => {
                onError?.(err.message);
                callback({ draw: data.draw, recordsTotal: 0, recordsFiltered: 0, data: [] });
              });
          },
          initComplete(this: { api: () => { columns: () => { every: (fn: (this: HeaderColumn) => void) => void } } }) {
            placeToolbar();
            this.api()
              .columns()
              .every(function () {
                const column = this;
                const header = column.header();
                if (!header) return;
                if (header.classList.contains("dt-select")) {
                  header.replaceChildren();
                  const box = document.createElement("input");
                  box.type = "checkbox";
                  box.className = "select-all";
                  box.setAttribute("aria-label", "Select rows on this page");
                  header.append(box);
                  return;
                }
                const title = (header.textContent || "").trim();
                if (!title) return;
                const label = document.createElement("div");
                label.className = "dt-head-label";
                label.textContent = title;
                const order = header.querySelector(".dt-column-order");
                header.replaceChildren(label);
                if (order) header.append(order);
                const settings = (column as unknown as { settings: () => Array<{ aoColumns: Array<{ bSearchable: boolean }> }>; index: () => number }).settings()[0];
                if (!settings?.aoColumns?.[column.index()]?.bSearchable) return;
                const input = document.createElement("input");
                input.className = "control dt-col-filter";
                input.placeholder = `Filter ${title.toLowerCase()}`;
                input.addEventListener("click", (event) => event.stopPropagation());
                input.addEventListener("mousedown", (event) => event.stopPropagation());
                input.addEventListener("keydown", (event) => event.stopPropagation());
                header.append(input);
                let timer = 0;
                input.addEventListener("input", () => {
                  window.clearTimeout(timer);
                  timer = window.setTimeout(() => {
                    const current = input.dataset.value ?? "";
                    if (current !== input.value) {
                      input.dataset.value = input.value;
                      column.search(input.value).draw();
                    }
                  }, 300);
                });
              });
          },
        } as never}
      />
      {toolbar ? (
        <div className="dt-toolbar" ref={toolbarRef}>
          {toolbar({ selected, clear })}
        </div>
      ) : null}
    </div>
  );
}

type HeaderColumn = {
  header: () => HTMLElement | null;
  index: () => number;
  search: (value: string) => { draw: () => void };
};
