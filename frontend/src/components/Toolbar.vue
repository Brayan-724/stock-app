<script setup lang="ts">
import { computed, effect, ref } from 'vue';
import { useWindowScroll } from '@vueuse/core';

import { useFiltersStore } from '../filters';
import Filters from './Filters.vue';
import TabButton from './TabButton.vue';
import FiltersIcon from '../icons/FiltersIcon.vue';
import SearchIcon from '../icons/SearchIcon.vue';
import UserIcon from '../icons/UserIcon.vue';

const filters = useFiltersStore();
const { y: yScroll } = useWindowScroll()
const scrolled = computed(() => yScroll.value < 50);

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
  <div role="toolbar" class="
      fixed md:sticky bottom-0 md:bottom-auto md:top-5 inset-x-0 p-7 md:p-2 md:pt-0 md:w-xs
      bg-[linear-gradient(0deg,black_10%,transparent)] md:bg-none z-40
      group
    " :data-scrolled="scrolled">
    <nav role="tablist" class="grid h-18 md:h-12 transition-all duration-600 ease-out-back"
      :class="{ 'gap-4 grid-cols-[72px_1fr_auto]': !isSearchOpened, 'gap-0 grid-cols-[1fr_0px_0px]': isSearchOpened }">
      <div class="
          glass-bar grid grid-cols-[4.5rem_1fr] md:grid-cols-[3rem_1fr] h-18 md:h-12
          transition-all duration-400 ease-out-back md:ease-out
          group-data-[scrolled='true']:md:border-transparent
          has-focus-visible:border-stone-300 has-focus-visible:bg-stone-50/20
          hover:scale-105 md:hover:scale-100
          overflow-hidden
        "
        :class="{ 'w-18 md:w-12 bg-stone-800/25': isDefaultView, 'w-full bg-stone-50/15': isSearchOpened, 'scale-0 md:scale-100 md:w-12': isFiltersOpened }"
        :aria-hidden="isFiltersOpened">

        <button role="tab" id="tab-search-btn" :tabindex="isFiltersOpened ? -1 : 0" aria-label="Search"
          aria-controls="tab-search" :aria-selected="isSearchOpened"
          class="flex flex-2 size-18 md:size-12 justify-center items-center focus:outline-none rounded-4xl hover:bg-stone-50/20! cursor-pointer"
          :class="{ 'focus-visible:bg-stone-50/15': isSearchOpened }" @click="isSearchOpened = !isSearchOpened">
          <SearchIcon size="1em" class="text-[32px] md:text-[26px]" :class="{ 'text-amber-300': !!filters.search }" />

        </button>

        <div role="tabpanel" id="tab-search" aria-labelledby="tab-search-btn" :aria-expanded="isSearchOpened"
          class="flex w-full h-full pl-2 transition-all" :class="{ 'opacity-0 w-0': !isSearchOpened }">
          <input :tabindex="isSearchOpened ? 0 : -1" name="search-ticker" type="search" placeholder="Search ticker"
            @input="(ev: globalThis.KeyboardEvent) => { filters.search = ev.currentTarget.value; filters.nextVersion(); }"
            class="w-full pr-4 md:pr-0 text-white text-3xl md:text-xl focus:outline-none"
            :aria-hidden="!isSearchOpened" />
        </div>
      </div>

      <div />

      <div class="
          flex md:gap-2 relative justify-end glass-bar group-data-[scrolled='true']:md:border-transparent
          transition-all duration-400 ease-out-back md:ease-eut"
        :class="{ 'scale-0 md:opacity-0': isSearchOpened, 'scale-0 md:scale-100': isFiltersOpened }">
        <TabButton id="tab-filters-btn" aria-label="Filters" aria-controls="tab-filters"
          :tabindex="isDefaultView ? 0 : -1" class="rounded-r-none border-r-transparent md:rounded-r-4xl"
          @click="isFiltersOpened = !isFiltersOpened">
          <FiltersIcon size="32px" />
        </TabButton>

        <TabButton id="tab-profile-btn" aria-label="Profile" aria-controls="tab-profile"
          :tabindex="isDefaultView ? 0 : -1" class="rounded-l-none border-l-transparent md:rounded-l-4xl"
          :aria-hidden="!isDefaultView">
          <UserIcon size="32px" />
        </TabButton>
      </div>
    </nav>
  </div>

  <Teleport to="body">
    <div class="fixed inset-0 bg-stone-900/30 backdrop-blur-[2px] transition-all duration-400 z-50"
      :class="{ 'opacity-0 pointer-events-none': !isFiltersOpened }" aria-hidden="true" />

    <Filters :is-opened="isFiltersOpened" @close="() => isFiltersOpened = false" />
  </Teleport>
</template>
