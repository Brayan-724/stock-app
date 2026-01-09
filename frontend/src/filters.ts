import { defineStore } from "pinia";

export interface Filters {
  /**
   * unique id for pagination key.
   * Ensures the view is always updated
   */
  version: number;

  search?: string;
  targetMin?: number;
  targetMax?: number;
  changeMin?: number;
  changeMax?: number;
  limit: number;
  sort: string;
  /** whenever sort is in ascending order  */
  order: boolean;
}

const defaultFilters = () => ({
  version: 0,

  sort: "ticker",
  limit: 25,
  order: false,
} satisfies Filters as Filters);

export const useFiltersStore = defineStore("filters", {
  state: defaultFilters,
  getters: {
    listURL: (state) => filtersToListURL(state),
  },

  actions: {
    clearSearch() {
      this.search = "";
    },
    nextVersion() {
      this.version++;
    },
    key(k: any) {
      return `${this.version}-${k}`;
    },
  },
});

export function filtersToListURL(filters: Filters): URL {
  const url = new URL(import.meta.env.VITE_API_HOST + "/list");

  filters.search && url.searchParams.set("search", filters.search);
  filters.sort && url.searchParams.set("sort", filters.sort);

  url.searchParams.set("order", !filters.order ? "ASC" : "DESC");

  // This checks cause intentionally that zeroed values don't reflect to query.
  // It is because zero values are not relevant, ex. setting zero to `target_min`
  // means the same as not provided

  filters.limit &&
    url.searchParams.set("limit", (filters.limit | 0).toString());

  filters.targetMin &&
    url.searchParams.set("target_min", filters.targetMin.toPrecision(3));
  filters.targetMax &&
    url.searchParams.set("target_max", filters.targetMax.toPrecision(3));

  filters.changeMin &&
    url.searchParams.set("change_min", filters.changeMin.toPrecision(3));
  filters.changeMax &&
    url.searchParams.set("change_max", filters.changeMax.toPrecision(3));

  return url;
}
