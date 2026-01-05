import { defineStore } from "pinia";

export interface Pagination {
  pages: number[];
  lastPageSize: number;
  readyToLoad: boolean;
}

const defaultPagination = () => ({
  pages: [0],
  lastPageSize: 0,
  readyToLoad: false,
} satisfies Pagination as Pagination);

export const usePagination = defineStore("pagination", {
  state: defaultPagination,
  getters: {
    lastItem(state) {
      return (state.pages[state.pages.length - 1] ?? 0) + state.lastPageSize;
    },
  },
  actions: {
    loaded(pageSize: number) {
      console.log("LOADED;", this)
      this.lastPageSize = pageSize;
      this.readyToLoad = true;
    },
    reachedEnd() {
      this.pages.pop();
    },
    nextPage() {
      if (this.readyToLoad) {
        this.pages.push(this.lastItem);
        this.readyToLoad = false;
      }
    },
  },
});
