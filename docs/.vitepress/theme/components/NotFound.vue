<script setup lang="ts">
// Custom 404 page with a search box. The box opens the built-in local search
// with the typed text, so the search works without a server.
import { onMounted, ref } from 'vue'
import { useData, withBase } from 'vitepress'

const { theme } = useData()
const query = ref('')

onMounted(() => {
  // Suggest the last part of the missing URL as the search text.
  const last = decodeURIComponent(location.pathname.split('/').filter(Boolean).pop() ?? '')
  query.value = last.replace(/\.html$/, '').replace(/[-_]+/g, ' ')
})

function search() {
  sessionStorage.setItem('vitepress:local-search-filter', query.value)
  window.dispatchEvent(new KeyboardEvent('keydown', { key: 'k', ctrlKey: true, metaKey: true }))
}
</script>

<template>
  <div class="not-found">
    <p class="code">404</p>
    <h1>{{ theme.notFound?.title ?? 'Page not found' }}</h1>
    <form role="search" @submit.prevent="search">
      <label for="not-found-search">Search the reference</label>
      <div class="row">
        <input id="not-found-search" v-model="query" type="search" autocomplete="off" />
        <button type="submit">Search</button>
      </div>
    </form>
    <p><a :href="withBase('/')">{{ theme.notFound?.linkText ?? 'Go to the home page' }}</a></p>
  </div>
</template>

<style scoped>
.not-found {
  max-width: 480px;
  margin: 0 auto;
  padding: 64px 24px;
}
.code {
  font-family: var(--vp-font-family-mono);
  font-size: 48px;
  font-weight: 600;
}
h1 {
  margin: 8px 0 24px;
  font-size: 20px;
}
label {
  display: block;
  margin-bottom: 4px;
  font-weight: 600;
}
.row {
  display: flex;
  gap: 8px;
}
input {
  flex: 1;
  padding: 6px 8px;
  border: 1px solid var(--vp-c-divider);
  border-radius: 4px;
  background: var(--vp-c-bg-soft);
}
button {
  padding: 6px 12px;
  border-radius: 4px;
  background: var(--vp-c-brand-3);
  color: var(--vp-c-white);
  font-weight: 600;
}
a {
  display: inline-block;
  margin-top: 24px;
  color: var(--vp-c-brand-1);
}
</style>
