<script setup lang="ts">
import { onBeforeMount, ref } from 'vue';
import type { StockTicker } from '../ticker';
import Ticker from './Ticker.vue';
import { useFiltersStore } from '../filters';

const props = defineProps<{ offset: number, lastItem: number }>()
const emit = defineEmits<{
  loaded: [size: number],
  reachedEnd: [],
}>()

const market = ref<StockTicker[]>([])
const loading = ref<boolean>(true)

onBeforeMount(() => {
  const url = useFiltersStore().listURL;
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
      } else {
        console.error(err)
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

  <template v-for="(ticker, index) in market" :key="ticker.ticker">
    <Ticker v-bind="ticker" />

    <div v-if="index + offset != lastItem - 1" role="separator" class="h-px bg-stone-700 w-full my-3 rounded-full" />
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
