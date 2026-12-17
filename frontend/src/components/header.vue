<script setup lang="ts">
import { Expand, Fold } from "@element-plus/icons-vue";

withDefaults(
  defineProps<{
    isCollapsed?: boolean;
  }>(),
  {
    isCollapsed: false,
  }
);

defineEmits<{
  (event: "toggle-collapse"): void;
}>();
</script>
<template>
  <div class="flex items-center space-x-4">
    <div class="text-xl font-bold text-blue-600">MISTY CAMP</div>
    <el-button link class="flex items-center justify-center w-8 h-8" @click="$emit('toggle-collapse')">
      <el-icon :size="20" class="text-gray-600">
        <component :is="isCollapsed ? Expand : Fold"/>
      </el-icon>
    </el-button>
    <el-breadcrumb separator="/">
      <el-breadcrumb-item v-for="(record, index) in $route.matched" :key="index" class="breadcrumb-item">
        <router-link v-if="index < $route.matched.length - 1" :to="record.path">
          {{ record.meta.title }}
        </router-link>
        <span v-else>{{ record.meta.title }}</span>
      </el-breadcrumb-item>
    </el-breadcrumb>
  </div>
  <div class="flex items-center space-x-4">
  </div>
</template>

<style scoped>
.el-tooltip__trigger:focus-visible {
  outline: unset;
}

/*或者是下面这个*/

.el-tooltip__trigger:first-child:focus-visible {
  outline: unset;
}
</style>
