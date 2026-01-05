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
    listURL(state) {
      const url = new URL(import.meta.env.VITE_API_HOST + "/list");

      state.search && url.searchParams.set("search", state.search);
      state.sort && url.searchParams.set("sort", state.sort);

      url.searchParams.set("order", !state.order ? "ASC" : "DESC");

      // This checks cause intentionally that zeroed values don't reflect to query.
      // It is because zero values are not relevant, ex. setting zero to `target_min`
      // means the same as not provided

      state.limit &&
        url.searchParams.set("limit", (state.limit | 0).toString());

      state.targetMin &&
        url.searchParams.set("target_min", state.targetMin.toPrecision(3));
      state.targetMax &&
        url.searchParams.set("target_max", state.targetMax.toPrecision(3));

      state.changeMin &&
        url.searchParams.set("change_min", state.changeMin.toPrecision(3));
      state.changeMax &&
        url.searchParams.set("change_max", state.changeMax.toPrecision(3));

      return url;
    },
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
