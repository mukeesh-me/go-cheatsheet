<script setup lang="ts">
// Filter field for the standard library index. It filters the table rows by
// import path or purpose as the reader types. It runs in the browser only.
import { onMounted, ref, watch } from 'vue'

const query = ref('')
const shown = ref(0)
const total = ref(0)

function apply() {
  const q = query.value.trim().toLowerCase()
  let count = 0
  for (const table of document.querySelectorAll<HTMLTableElement>('.vp-doc table')) {
    let visible = 0
    for (const row of table.querySelectorAll<HTMLTableRowElement>('tbody tr')) {
      const match = !q || (row.textContent ?? '').toLowerCase().includes(q)
      row.style.display = match ? '' : 'none'
      if (match) visible++
    }
    count += visible
    table.style.display = visible ? '' : 'none'
    const heading = table.previousElementSibling as HTMLElement | null
    if (heading?.tagName === 'H2') heading.style.display = visible ? '' : 'none'
  }
  shown.value = count
}

onMounted(() => {
  total.value = document.querySelectorAll('.vp-doc table tbody tr').length
  apply()
})
watch(query, apply)
</script>

<template>
  <div class="stdlib-filter">
    <label for="stdlib-filter-input">Filter packages</label>
    <input
      id="stdlib-filter-input"
      v-model="query"
      type="search"
      placeholder="Path or purpose, for example json or compress"
      autocomplete="off"
    />
    <span class="count" aria-live="polite">{{ shown }} of {{ total }}</span>
  </div>
</template>

<style scoped>
.stdlib-filter {
  position: sticky;
  top: var(--vp-nav-height);
  z-index: 10;
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 16px 0;
  padding: 8px 0;
  background: var(--vp-c-bg);
}
label {
  font-size: 14px;
  font-weight: 600;
}
input {
  flex: 1;
  padding: 4px 8px;
  border: 1px solid var(--vp-c-divider);
  border-radius: 4px;
  background: var(--vp-c-bg-soft);
  font-family: var(--vp-font-family-mono);
  font-size: 14px;
}
input:focus {
  outline: 2px solid var(--vp-c-brand-1);
}
.count {
  font-size: 13px;
  color: var(--vp-c-text-2);
}
</style>
