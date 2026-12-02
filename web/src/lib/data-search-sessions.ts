import type { SearchResult, SearchSpec } from "../data-search/types";

export type SearchSession = {
  result: Omit<SearchResult, "rows">;
  spec: SearchSpec;
  page: number;
  pageSize: number;
  sort: SearchSpec["sort"];
};
const prefix = "secfabric-data-sessions:";
const memory = new Map<number, Record<string, SearchSession>>();

function valid(value: SearchSession): boolean {
  return (
    !!value &&
    typeof value.result?.id === "string" &&
    typeof value.spec?.kind === "string" &&
    Array.isArray(value.result.sources) &&
    value.result.sources.every(
      (source) =>
        source &&
        typeof source.deviceId === "number" &&
        typeof source.local === "object",
    ) &&
    Number.isFinite(value.result.basis?.fetched) &&
    Number.isFinite(value.result.basis?.matched) &&
    Number.isInteger(value.page) &&
    value.page > 0 &&
    [50, 100, 200].includes(value.pageSize) &&
    (!value.sort ||
      (Array.isArray(value.sort) &&
        value.sort.every(
          (sort) =>
            sort &&
            typeof sort.field === "string" &&
            typeof sort.desc === "boolean",
        )))
  );
}

export function loadSearchSessions(
  user: number,
): Record<string, SearchSession> {
  try {
    const data = JSON.parse(sessionStorage.getItem(prefix + user) ?? "null");
    if (
      data?.version === 1 &&
      data.sessions &&
      typeof data.sessions === "object" &&
      !Array.isArray(data.sessions) &&
      Object.values(data.sessions).every((value) =>
        valid(value as SearchSession),
      )
    ) {
      memory.set(user, data.sessions);
      return data.sessions;
    }
  } catch {
    /* Browsers can disable storage; route navigation still uses memory. */
  }
  return memory.get(user) ?? {};
}

export function saveSearchSessions(
  user: number,
  sessions: Record<string, SearchSession>,
) {
  // Persist only metadata needed to re-read the existing server session, never rows.
  const metadata = Object.fromEntries(
    Object.entries(sessions).map(([tab, value]) => {
      const { id, status, partial, sources, basis, latencyMs, time } =
        value.result;
      return [
        tab,
        {
          ...value,
          result: { id, status, partial, sources, basis, latencyMs, time },
        },
      ];
    }),
  );
  memory.set(user, metadata);
  sessionStorage.setItem(
    prefix + user,
    JSON.stringify({ version: 1, sessions: metadata }),
  );
}

export function clearSearchSessions() {
  memory.clear();
  try {
    for (const key of Object.keys(sessionStorage)) {
      if (key.startsWith(prefix)) sessionStorage.removeItem(key);
    }
  } catch {
    /* Memory is cleared even when browser storage is unavailable. */
  }
}
