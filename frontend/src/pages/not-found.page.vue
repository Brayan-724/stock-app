<script setup lang="ts">
</script>

<template>
  <h1 class="text-8xl font-title text-center">404</h1>
  <h2 class="text-xl mt-4 text-center">Page not found</h2>

  <div class="flex justify-center mt-4">
    <button class="
      text-xl w-fit bg-stone-200/15 glass-bar p-1 px-3 text-center cursor-pointer
      hover:bg-stone-200/20
      " @click="$router.push('/')">
      Go to index
    </button>
  </div>
</template>
