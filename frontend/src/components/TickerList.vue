<script setup lang="ts">
import { onBeforeMount, ref } from 'vue';
import type { StockTicker } from '../ticker';
import Ticker from './Ticker.vue';
import { usePagination } from '../pagination';

const { sidebarVariant = true, ...props } = defineProps<{ offset: number, pageSize: number, provideUrl: (() => URL), sidebarVariant?: boolean }>()
const emit = defineEmits<{
  loaded: [size: number],
  reachedEnd: [],
}>()

const pagination = usePagination();

const market = ref<StockTicker[]>([])
const loading = ref<boolean>(true)
const failed = ref<string | null>(null)

onBeforeMount(() => {
  const url = props.provideUrl()
  url.searchParams.set("offset", (props.offset | 0).toString())

  fetch(url)
    .then(res => res.ok ? res.json() : Promise.reject(res))
    .then(res => {
      if (res.length != 0) {
        market.value = res
        emit("loaded", res.length)
      } else {
        emit("reachedEnd")
      }
    })
    .catch(async err => {
      if (err instanceof Response) {
        let body = await err.json()

        console.error(body.message)
        failed.value = body.message
      } else {
        console.error(err)
        failed.value = "Cannot fetch data"
      }
    })
    .finally(() => {
      loading.value = false
    })
})

</script>

<template>
  <div v-if="loading" class="flex w-full justify-center">
    <span class="loader"></span>
  </div>

  <div v-if="failed != null" class="flex w-full justify-center">
    {{ failed }}
  </div>

  <template v-for="(ticker, index) in market" :key="ticker.ticker">
    <Ticker v-bind="ticker" :sidebar-variant="sidebarVariant"
      :class="{ [`animate-fade-in animate-delay opacity-0`]: offset == 0 || !sidebarVariant }"
      :style="{ '--tw-delay-index': index + offset, '--tw-delay-ms': `${150 / ((props.pageSize ?? 10) + 1)}ms` }" :aria-posinset="index + offset" />

    <div v-if="sidebarVariant && index + offset != pagination.lastItem - 1"
      class="h-px bg-stone-700 w-full my-3 rounded-full"
      :class="{ [`animate-fade-in animate-delay-10 opacity-0`]: offset == 0 }" :style="{ '--tw-delay-index': index }" />
  </template>
</template>

<style scoped>
/* Loader modified from https://cssloaders.github.io/ */
.loader {
  width: 48px;
  height: 48px;
  display: inline-block;
  position: relative;
  box-sizing: border-box;
  animation: rotation 1s linear infinite;
}

.loader::after,
.loader::before {
  content: '';
  box-sizing: border-box;
  position: absolute;
  left: 0;
  top: 0;
  background: #FF3D00;
  width: 6px;
  height: 6px;
  transform: translate(150%, 150%);
  border-radius: 50%;
}

.loader::before {
  left: auto;
  top: auto;
  right: 0;
  bottom: 0;
  transform: translate(-150%, -150%);
}

@keyframes rotation {
  0% {
    transform: rotate(0deg);
  }

  100% {
    transform: rotate(360deg);
  }
}
</style>
