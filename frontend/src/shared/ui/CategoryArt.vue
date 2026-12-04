<script setup>
defineProps({ index: { type: Number, default: 0 }, large: Boolean });
</script>
<template>
  <svg
    viewBox="0 0 240 160"
    fill="none"
    aria-hidden="true"
    :class="['category-art', { large }]"
  >
    <template v-if="index % 6 === 0">
      <rect
        x="41"
        y="27"
        width="155"
        height="104"
        rx="10"
        fill="#344c7f"
        transform="rotate(-5 120 80)"
      />
      <rect
        x="50"
        y="36"
        width="137"
        height="83"
        rx="4"
        fill="#e6f4ff"
        transform="rotate(-5 120 80)"
      />
      <path
        d="m94 61-16 16 16 16m48-32 16 16-16 16m-17-40-12 48"
        stroke="#0099f7"
        stroke-width="7"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
      <path d="M22 133h194l-16 11H39l-17-11Z" fill="#8ba4d3" />
      <circle cx="195" cy="38" r="18" fill="#a8eac5" />
      <path
        d="m187 38 6 6 10-13"
        stroke="#2c7655"
        stroke-width="4"
        stroke-linecap="round"
      />
    </template>
    <template v-else-if="index % 6 === 1">
      <rect
        x="51"
        y="30"
        width="106"
        height="117"
        rx="9"
        fill="#fff"
        transform="rotate(-9 105 85)"
      />
      <rect
        x="69"
        y="45"
        width="70"
        height="53"
        rx="4"
        fill="#a88bde"
        transform="rotate(-9 105 85)"
      />
      <circle cx="92" cy="67" r="12" fill="#fcd687" />
      <path d="m71 96 24-24 20 17 20-30 6 27" fill="#d6c6f5" />
      <path
        d="m73 113 55-8m-52 20 33-5"
        stroke="#b6c0d0"
        stroke-width="5"
        stroke-linecap="round"
      />
      <path d="m164 34 15 9-51 88-19 10 1-21 54-86Z" fill="#ffb36b" />
      <path d="m110 120 18 11-19 10 1-21Z" fill="#575072" />
      <path d="m164 34 5-8a8 8 0 0 1 14 8l-4 9-15-9Z" fill="#f37f94" />
    </template>
    <template v-else-if="index % 6 === 2">
      <path d="m37 51 84-17 1 103-82 7-3-93Z" fill="#6c7ec5" />
      <path d="m121 34 78 19-4 91-73-7-1-103Z" fill="#97a6e2" />
      <path d="m47 41 74 15v81l-72-16-2-80Z" fill="#fff" />
      <path d="m121 56 70-12-3 78-66 15-1-81Z" fill="#eef1ff" />
      <path
        d="m59 61 47 10M59 76l47 10M59 91l34 7m43-29 40-7m-40 23 40-7m-40 23 29-5"
        stroke="#a0aed4"
        stroke-width="4"
        stroke-linecap="round"
      />
      <circle cx="177" cy="33" r="20" fill="#ffc861" />
      <path
        d="m168 33 6 6 11-14"
        stroke="#95620e"
        stroke-width="4"
        stroke-linecap="round"
      />
    </template>
    <template v-else-if="index % 6 === 3">
      <rect
        x="45"
        y="53"
        width="151"
        height="89"
        rx="16"
        fill="#435965"
        transform="rotate(-5 120 90)"
      />
      <path d="m80 52 11-19h53l13 19" fill="#526e7c" />
      <circle cx="121" cy="94" r="36" fill="#233f4d" />
      <circle cx="121" cy="94" r="27" fill="#76ced1" />
      <circle cx="121" cy="94" r="18" fill="#368f9c" />
      <circle cx="114" cy="86" r="7" fill="#b7ebed" />
      <rect x="162" y="64" width="21" height="12" rx="4" fill="#c9f3dc" />
      <path
        d="m48 28 5-13 5 13 13 5-13 5-5 13-5-13-13-5 13-5Z"
        fill="#ffbd6a"
      />
    </template>
    <template v-else-if="index % 6 === 4">
      <path
        d="M62 50h99v57a32 32 0 0 1-32 32H94a32 32 0 0 1-32-32V50Z"
        fill="#f69876"
      />
      <path
        d="M161 64h12a25 25 0 0 1 0 50h-17"
        stroke="#f69876"
        stroke-width="13"
      />
      <path
        d="M85 34c-14-14 14-14 0-28m32 28c-14-14 14-14 0-28m31 28c-14-14 14-14 0-28"
        stroke="#efc4b5"
        stroke-width="5"
        stroke-linecap="round"
      />
      <ellipse cx="111" cy="51" rx="49" ry="10" fill="#ffc7af" />
      <path
        d="M42 145h143"
        stroke="#d8c0b9"
        stroke-width="6"
        stroke-linecap="round"
      />
      <path
        d="m177 17 4 11 12 4-12 4-4 12-4-12-12-4 12-4 4-11Z"
        fill="#e4ae50"
      />
    </template>
    <template v-else>
      <rect
        x="53"
        y="35"
        width="128"
        height="108"
        rx="14"
        fill="#74b6a0"
        transform="rotate(7 120 90)"
      />
      <rect
        x="66"
        y="47"
        width="103"
        height="82"
        rx="7"
        fill="#e4f7ed"
        transform="rotate(7 120 90)"
      />
      <path
        d="m87 76 18 15 35-31"
        stroke="#47a383"
        stroke-width="9"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
      <path
        d="m83 112 57 7"
        stroke="#a0d4c0"
        stroke-width="6"
        stroke-linecap="round"
      />
      <circle cx="181" cy="45" r="22" fill="#ffcd70" />
      <path
        d="M181 33v24m-12-12h24"
        stroke="#a87424"
        stroke-width="5"
        stroke-linecap="round"
      />
    </template>
  </svg>
</template>
