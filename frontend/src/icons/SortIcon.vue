<script setup lang="ts">
defineProps<{ size?: number, disableUp?: boolean, disableDown?: boolean, disableColor?: string }>()
</script>

<template>
  <svg xmlns="http://www.w3.org/2000/svg" :width="size ?? 24" :height="size ?? 24" viewBox="0 0 28 24" fill="none"
    stroke="currentColor" stroke-width="4" stroke-linecap="round" stroke-linejoin="round"
    class="lucide lucide-arrow-down-up-icon lucide-arrow-down-up">
    <g :stroke="disableDown ? disableColor : ''">
      <path d="m2 15 5 5 5-5" />
      <path d="M7 20V4" />
    </g>
    <g :stroke="disableUp ? disableColor : ''">
      <path d="m26 8-5-5-5 5" />
      <path d="M21 4v16" />
    </g>
  </svg>
</template>
