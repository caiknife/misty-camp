<script setup lang="ts">
import { HomeFilled, Tools } from "@element-plus/icons-vue";
import { useRoute } from "vue-router";
import { ref } from "vue";

const route = useRoute();
const activeIndex = ref(route.path);

withDefaults(
  defineProps<{
    isCollapsed?: boolean;
  }>(),
  {
    isCollapsed: false,
  }
);
</script>

<template>
  <el-scrollbar class="flex-1">
    <el-menu
      :default-active="activeIndex"
      class="border-none h-full"
      background-color="#ffffff"
      text-color="#303133"
      active-text-color="#409EFF"
      router
      :collapse="isCollapsed"
      :collapse-transition="false"
    >
      <el-menu-item index="/">
        <el-icon>
          <HomeFilled/>
        </el-icon>
        <span>首页</span>
      </el-menu-item>
      <el-menu-item index="/setting">
        <el-icon>
          <Tools/>
        </el-icon>
        <span>设置</span>
      </el-menu-item>
    </el-menu>
  </el-scrollbar>

</template>

<style scoped>

</style>
