<template>
  <div class="flex-1 p-6 overflow-auto">
    <el-card shadow="hover" class="border-0">
      <template #header>
        <div class="flex items-center">
          <i class="el-icon-folder text-blue-500 text-lg mr-3"></i>
          <span class="font-medium text-gray-800">当前下载路径</span>
        </div>
      </template>
      <div class="bg-gray-50 p-4 rounded-lg">
        <div class="flex items-center">
          <i class="el-icon-folder-opened text-gray-500 mr-3 text-xl"></i>
          <span class="text-gray-700 font-mono">{{ pref.currentDownloadPath }}</span>
        </div>
      </div>
    </el-card>
    <el-divider></el-divider>
    <el-card shadow="hover" class="border-0">
      <template #header>
        <div class="flex items-center">
          <i class="el-icon-link text-green-500 text-lg mr-3"></i>
          <span class="font-medium text-gray-800">下载地址</span>
        </div>
      </template>
      <div class="space-y-4">
        <div class="flex space-x-3">
          <el-input
            v-model="downloadUrl"
            placeholder="请输入BandCamp专辑或单曲页面地址"
            size="large"
            clearable
          >
            <template #prepend>
              <span class="text-gray-500">URL:</span>
            </template>
          </el-input>

          <el-button
            type="primary"
            size="large"
            icon="Download"
            :loading="loading.download"
            @click="startDownload()"
            class="whitespace-nowrap"
          >
            开始下载
          </el-button>
        </div>

        <div class="text-sm text-gray-500 flex items-center">
          <i class="el-icon-info mr-2"></i>
          提示：支持多种协议，请确保地址有效
        </div>
      </div>
    </el-card>
    <el-divider></el-divider>
    <el-card shadow="hover" class="border-0">
      <template #header>
        <div class="flex items-center justify-between">
          <div class="flex items-center">
            <i class="el-icon-document text-purple-500 text-lg mr-3"></i>
            <span class="font-medium text-gray-800">下载日志</span>
          </div>
        </div>
      </template>

      <div class="bg-gray-50 rounded-lg p-4">
        <div class="text-center py-8 text-gray-400">
          <i class="el-icon-document text-4xl mb-3 opacity-30"></i>
          <p>暂无下载记录</p>
        </div>
        <div class="space-y-3">
          <div
            class="flex items-start p-3 bg-white rounded-lg border border-gray-100 hover:border-blue-200 transition-colors">
            <i class="mt-1 mr-3 el-message-icon--success text-green-500"></i>
            <div class="flex-1">
              <div class="flex justify-between items-start">
                <span class="font-medium text-gray-800">title</span>
                <span class="text-xs text-gray-500">time</span>
              </div>
              <p class="text-sm text-gray-600 mt-1">message</p>
            </div>
          </div>
          <div
            class="flex items-start p-3 bg-white rounded-lg border border-gray-100 hover:border-blue-200 transition-colors">
            <i class="mt-1 mr-3 el-message-icon--error text-red-500"></i>
            <div class="flex-1">
              <div class="flex justify-between items-start">
                <span class="font-medium text-gray-800">title</span>
                <span class="text-xs text-gray-500">time</span>
              </div>
              <p class="text-sm text-gray-600 mt-1">message</p>
            </div>
          </div>
          <div
            class="flex items-start p-3 bg-white rounded-lg border border-gray-100 hover:border-blue-200 transition-colors">
            <i class="mt-1 mr-3 el-message-icon--info text-blue-500"></i>
            <div class="flex-1">
              <div class="flex justify-between items-start">
                <span class="font-medium text-gray-800">title</span>
                <span class="text-xs text-gray-500">time</span>
              </div>
              <p class="text-sm text-gray-600 mt-1">message</p>
            </div>
          </div>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import {onMounted, onUnmounted, reactive, ref} from "vue";
import {GetPreference} from "wailsjs/go/services/preferenceService";
import {message} from "@/utils/message.js";
import {EventsOffAll, EventsOn} from "wailsjs/runtime/runtime.js";
import {StartDownload} from "wailsjs/go/services/downloadService.js";
import {enums} from "wailsjs/go/models.ts";

const downloadUrl = ref("")

const pref = reactive({
  currentDownloadPath: "",
})

const loading = reactive({
  download: false,
})

const getPreference = async () => {
  try {
    let resp = await GetPreference()
    Object.assign(pref, resp)
  } catch (error) {
    message(error)
  }
}

const startDownload = async () => {
  loading.download = true;
  try {
    let resp = await StartDownload(downloadUrl.value);
  } catch (error) {
    message(error)
  } finally {
    loading.download = false;
  }
}

onMounted(async () => {
  await getPreference()
  
  EventsOn(enums.Event.Download, (data) => {
    console.log(data)
  })
  EventsOn(enums.Event.Errors, (data) => {
    console.log(data)
  })
})

onUnmounted(() => {
  EventsOffAll()
})
</script>

<style scoped>

</style>
