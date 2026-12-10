<script setup lang="ts">
// Home page grid: every page, grouped like the sidebar.
import { computed } from 'vue'
import { useData, withBase, type DefaultTheme } from 'vitepress'

type Item = DefaultTheme.SidebarItem
const { theme } = useData()

const groups = computed(() => {
  const sidebar = theme.value.sidebar as Item[]
  return sidebar.map((group) => ({
    text: group.text,
    sections: [
      { text: '', links: (group.items ?? []).filter((i) => i.link) },
      ...(group.items ?? [])
        .filter((i) => i.items)
        .map((sub) => ({ text: sub.text, links: sub.items ?? [] })),
    ].filter((s) => s.links.length > 0),
  }))
})
</script>

<template>
  <div class="page-grid">
    <section v-for="group in groups" :key="group.text" class="group">
      <h2 :id="group.text?.toLowerCase().replace(/\W+/g, '-')">{{ group.text }}</h2>
      <div class="sections">
        <div v-for="section in group.sections" :key="section.text" class="section">
          <h3 v-if="section.text">{{ section.text }}</h3>
          <ul>
            <li v-for="link in section.links" :key="link.link">
              <a :href="withBase(link.link!)">{{ link.text }}</a>
            </li>
          </ul>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.page-grid h2 {
  margin: 24px 0 8px;
  padding-top: 16px;
}
.sections {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 4px 24px;
}
.section h3 {
  margin: 8px 0 4px;
  font-size: 14px;
  color: var(--vp-c-text-2);
}
.section ul {
  margin: 0;
  padding-left: 0;
  list-style: none;
}
.section li {
  margin: 2px 0;
}
</style>
