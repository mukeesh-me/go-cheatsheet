<script setup lang="ts">
// Link to the exact section of the Go specification or of pkg.go.dev.
// Usage: <DocLink href="https://go.dev/ref/spec#Slice_expressions" />
// tools/cmd/checkentries confirms that the anchor exists.
import { computed } from 'vue'

const props = defineProps<{ href: string; label?: string }>()

const text = computed(() => {
  if (props.label) return props.label
  const url = new URL(props.href)
  if (url.host === 'go.dev' && url.pathname === '/ref/spec') return `Go spec: ${url.hash.slice(1).replace(/_/g, ' ')}`
  if (url.host === 'pkg.go.dev') return url.pathname.slice(1) + url.hash
  return url.host + url.pathname + url.hash
})
</script>

<template>
  <p class="doc-link">
    <span class="doc-link-label">Official docs:</span>
    <a :href="href" target="_blank" rel="noreferrer">{{ text }}</a>
  </p>
</template>

<style scoped>
.doc-link {
  margin: 8px 0 0;
  font-size: 13px;
  color: var(--vp-c-text-2);
}
.doc-link-label {
  margin-right: 6px;
}
.doc-link a {
  font-family: var(--vp-font-family-mono);
}
</style>
