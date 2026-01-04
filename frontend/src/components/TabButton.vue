<template>
  <button role="tab"
    class="
      flex justify-center items-center w-18 h-18 glass-bar transition-all
      focus:outline-none focus-visible:border-stone-300 focus-visible:bg-stone-50/20
      hover:bg-stone-50/30! cursor-pointer
    ">
    <slot />
  </button>
</template>
