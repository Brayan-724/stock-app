<script setup lang="ts">
import { computed, effect, ref } from 'vue';
import { vOnClickOutside } from "@vueuse/components"

import { useFiltersStore } from '../filters';
import TabButton from './TabButton.vue';
import FiltersIcon from '../icons/FiltersIcon.vue';
import SearchIcon from '../icons/SearchIcon.vue';
import UserIcon from '../icons/UserIcon.vue';
import SortIcon from '../icons/SortIcon.vue';

const filters = useFiltersStore();

const isSearchOpened = ref(false)
const isFiltersOpened = ref(false)

const isDefaultView = computed(() => !isSearchOpened.value && !isFiltersOpened.value)

effect(() => {
  if (isFiltersOpened.value) {
    document.body.style.overflow = "hidden"
  } else {
    document.body.style.overflow = "auto"
  }
})

</script>

<template>
  <div role="toolbar" class="fixed bottom-0 inset-x-0 px-7 py-7 bg-[linear-gradient(0deg,black_10%,transparent)] z-40">
    <!-- <div role="tabpanel" id="tab-filters" aria-labelledby="tab-filters-btn" hidden> TAB B </div> -->
    <!-- <div role="tabpanel" id="tab-profile" aria-labelledby="tab-profile-btn" hidden> TAB C </div> -->
    <nav role="tablist" class="grid h-18 transition-all duration-600 ease-out-back"
      :class="{ 'gap-4 grid-cols-[72px_1fr_auto]': !isSearchOpened, 'gap-0 grid-cols-[1fr_0px_0px]': isSearchOpened }">
      <div class="
          glass-bar grid grid-cols-[4.5rem_1fr] h-18
          transition-all duration-400 ease-out-back
          has-focus-visible:border-stone-300 has-focus-visible:bg-stone-50/20 hover:scale-105
          overflow-hidden
        "
        :class="{ 'w-18 bg-stone-800/25': isDefaultView, 'w-full bg-stone-50/15': isSearchOpened, 'scale-0': isFiltersOpened }"
        :aria-hidden="isFiltersOpened">

        <button role="tab" id="tab-search-btn" :tabindex="isFiltersOpened ? -1 : 0" aria-label="Search"
          aria-controls="tab-search" :aria-selected="isSearchOpened"
          class="flex flex-2 h-18 w-18 justify-center items-center focus:outline-none rounded-4xl hover:bg-stone-50/20! cursor-pointer"
          :class="{ 'focus-visible:bg-stone-50/15': isSearchOpened }" @click="isSearchOpened = !isSearchOpened">
          <SearchIcon size="32px" :class="{ 'text-amber-300': !!filters.search }" />

        </button>

        <div role="tabpanel" id="tab-search" aria-labelledby="tab-search-btn" :aria-expanded="isSearchOpened"
          class="flex w-full h-full pl-2 transition-all" :class="{ 'opacity-0 w-0': !isSearchOpened }">
          <input :tabindex="isSearchOpened ? 0 : -1" name="search-ticker" type="search" placeholder="Search ticker"
            @input="(ev: globalThis.KeyboardEvent) => {filters.search = ev.currentTarget.value; filters.nextVersion();} "
            class="w-full pr-4 text-white text-3xl focus:outline-none" :aria-hidden="!isSearchOpened" />
        </div>
      </div>

      <div />

      <div class="flex relative justify-end transition-all duration-400 ease-out-back glass-bar"
        :class="{ 'scale-0': !isDefaultView }">
        <TabButton id="tab-filters-btn" aria-label="Filters" aria-controls="tab-filters"
          :tabindex="isDefaultView ? 0 : -1" class="rounded-r-none border-r-transparent"
          @click="isFiltersOpened = !isFiltersOpened">
          <FiltersIcon size="32px" />
        </TabButton>

        <TabButton id="tab-profile-btn" aria-label="Profile" aria-controls="tab-profile"
          :tabindex="isDefaultView ? 0 : -1" class="rounded-l-none border-l-transparent" :aria-hidden="!isDefaultView">
          <UserIcon size="32px" />
        </TabButton>
      </div>
    </nav>
  </div>

  <Teleport to="body">
    <div class="fixed inset-0 bg-stone-900/30 backdrop-blur-[2px] transition-all duration-400 z-50"
      :class="{ 'opacity-0 pointer-events-none': !isFiltersOpened }" aria-hidden="true" />

    <div class="glass-bar fixed transition-all ease-out-back duration-400 w-[65vw] right-15 p-4 z-50"
      :class="{ 'bottom-15 scale-y-90 pointer-events-none opacity-0': !isFiltersOpened, 'bottom-20': isFiltersOpened }"
      v-on-click-outside="() => isFiltersOpened = false">

      <div role="select" class="px-4 py-2 flex items-center gap-2 h-7">
        <span class="mr-auto">Sort by</span>
        <span class="bg-stone-200/45 px-2 py-1 text-sm font-bold rounded-full">Ticker</span>
        <button class="
            w-7 h-7 flex justify-center items-center
            bg-blue-400/40 text-center text-sm font-bold rounded-full cursor-pointer border border-transparent
            hover:bg-blue-400/60
            focus:outline-none focus-visible:scale-105 focus-visible:border-stone-50/45
          " @click="filters.order = !filters.order">
          <SortIcon size="18" class="text-blue-200" :disable-down="filters.order" :disable-up="!filters.order"
            disable-color="var(--color-stone-300)" />
        </button>
      </div>

    </div>
  </Teleport>
</template>
