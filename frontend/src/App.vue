<script setup lang="ts">
import { vElementBounding } from '@vueuse/components'
import { useWindowSize } from '@vueuse/core'
import { computed, ref, type Ref } from 'vue';
import TickerList from './components/TickerList.vue';

const { height: winHeight } = useWindowSize()

const pages = ref<number[]>([0])
const lastPageSize = ref<number>(0)
const lastItem = computed(() => (pages.value[pages.value.length - 1] ?? 0) + lastPageSize.value)
const readyToLoad = ref<boolean>(false)

function nextPage() {
  if (readyToLoad.value) {
    pages.value.push(lastItem.value)
    readyToLoad.value = false
  }
}
</script>

<template>
  <div class="p-4" v-element-bounding="({ y, height }: { y: Ref<number>, height: Ref<number> }) => {
    y.value + height.value < winHeight + 200 ? nextPage() : null
  }">

    <TickerList v-for="pageOffset in pages" :key="pageOffset" :offset="pageOffset" :lastItem
      @loaded="(pageSize: number) => { lastPageSize = pageSize; readyToLoad = true }"
      @reachedEnd="() => pages.pop()"
    />

  </div>
</template>
