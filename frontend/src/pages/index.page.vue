<script setup lang="ts">
import { useWindowSize } from '@vueuse/core';
import TickerList from '../components/TickerList.vue';
import { filtersToListURL } from '../filters';
import { computed, ref, watch } from 'vue';

// https://tailwindcss.com/docs/responsive-design#overview
// md = 48rem
const DESKTOP_BREAKPOINT = 768;
const SIDEBAR_WIDTH = 320 + 64; // plus paddings
const TITLE_HEIGHT = 150;

const filtersVersion = ref(0);

const { width, height } = useWindowSize()
const cardsPerLine = computed(() => (width.value - (width.value > DESKTOP_BREAKPOINT ? SIDEBAR_WIDTH : 0)) / 250 | 0)
const totalLines = computed(() => (height.value - TITLE_HEIGHT) / 160 | 0)
const totalCards = computed(() => cardsPerLine.value * totalLines.value)
const trendingURL = (offset: number) => filtersToListURL({ 'sort': 'trending', 'limit': totalCards.value - offset, 'version': 0, 'order': true });

const pages = computed(() => Array(totalCards.value / 50 | 0 + 1).fill(0).map((__, i) => i * 50))

watch(cardsPerLine, () => filtersVersion.value++)
</script>

<template>
  <h1 class="my-6 text-4xl font-title text-center">Welcome average user</h1>

  <h2 class="text-lg px-4">Today's selection</h2>

  <section class="grid px-4 py-4 gap-4 grid-cols-[repeat(auto-fill,minmax(250px,1fr))]">

    <TickerList v-for="pageOffset in pages" :key="filtersVersion + '-' + pageOffset" :offset="pageOffset"
      :sidebar-variant="false" :provideUrl="() => trendingURL(pageOffset)" :pageSize="Math.min(50, totalCards)" />
  </section>
</template>
