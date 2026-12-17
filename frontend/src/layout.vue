<template>
  <div class="min-h-screen bg-gray-100">
    <!-- 顶部导航栏 -->
    <el-header class="flex items-center justify-between bg-white shadow-sm px-6 border-b border-gray-200">
      <Header :is-collapsed="isCollapsed" @toggle-collapse="toggleCollapse"/>
    </el-header>
    <div class="flex">
      <!-- 左侧导航菜单 -->
      <el-aside :width="isCollapsed ? '64px' : '200px'"
                class="h-[calc(100vh-60px)] bg-white shadow-sm w-64 overflow-y-auto">
        <Menu :is-collapsed="isCollapsed"/>
      </el-aside>
      <!-- 右侧主要内容区 -->
      <el-main class="p-6 overflow-y-auto h-[calc(100vh-60px)]">
        <div class="bg-white rounded-lg shadow-sm p-6">
          <div class="flex justify-between items-center mb-6">
            <PageTitle/>
          </div>
          <router-view/>
        </div>
      </el-main>
    </div>
  </div>
</template>

<script setup lang="ts">
import {ref} from "vue";
import Header from "@/components/header.vue";
import Menu from "@/components/menu.vue";
import PageTitle from "@/components/page_title.vue"

// 控制侧边栏折叠状态
const isCollapsed = ref(false)

// 切换折叠状态的方法
const toggleCollapse = () => {
  isCollapsed.value = !isCollapsed.value
}
</script>

<style scoped></style>
