<template>
  <button role="tab"
    class="
      flex justify-center items-center size-18 md:size-12 glass-bar transition-all
      md:border-transparent
      focus:outline-none focus-visible:border-stone-300 focus-visible:bg-stone-50/20
      hover:bg-stone-50/30! cursor-pointer
    ">
    <slot />
  </button>
</template>
