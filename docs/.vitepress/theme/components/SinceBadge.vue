<script setup lang="ts">
// "Go 1.x+" badge for a feature added in Go 1.18 or later (SPEC.md section 11).
// Usage: <SinceBadge v="1.21" />
// Behavior that depends on the go directive in go.mod, not on the toolchain:
// <SinceBadge v="1.22" mod />  renders "Go 1.22+ (go.mod)".
const props = defineProps<{ v: string; mod?: boolean }>()
const title = props.mod
  ? `Needs "go ${props.v}" or later in go.mod`
  : `Added in Go ${props.v}`
</script>

<template>
  <span class="since-badge" :title="title">Go {{ v }}+<template v-if="mod"> (go.mod)</template></span>
</template>

<style scoped>
.since-badge {
  display: inline-block;
  margin: 0 0 4px;
  padding: 0 8px;
  border: 1px solid var(--vp-c-brand-1);
  border-radius: 10px;
  font-family: var(--vp-font-family-mono);
  font-size: 12px;
  font-weight: 600;
  line-height: 20px;
  color: var(--vp-c-brand-1);
}
</style>
