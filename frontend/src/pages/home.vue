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
        <div v-if="downloadLogs.length===0" class="text-center py-8 text-gray-400">
          <i class="el-icon-document text-4xl mb-3 opacity-30"></i>
          <p>暂无下载记录</p>
        </div>
        <div v-else class="space-y-3">
          <div v-for="(log, index) in downloadLogs" :key="index"
               class="flex items-start p-3 bg-white rounded-lg border border-gray-100 hover:border-blue-200 transition-colors">
            <i class="mt-1 mr-3 el-message-icon--success text-green-500"></i>
            <div class="flex-1">
              <div class="flex justify-between items-start">
                <span class="font-medium text-gray-800">{{ log.title }}</span>
                <span class="text-xs text-gray-500">{{ log.time }}</span>
              </div>
              <p class="text-sm text-gray-600 mt-1">{{ log.message }}</p>
            </div>
          </div>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, reactive, ref } from "vue";
import { Events } from "@wailsio/runtime";

import { Download, Errors } from "../../bindings/events";
import { DownloadService, PreferenceService } from "../../bindings/github.com/caiknife/misty-camp/backend/services";
import { message, notification } from "@/utils/message";

interface DownloadLog {
  title: string;
  message: string;
  time: string;
}

const downloadUrl = ref("");

const downloadLogs = ref<DownloadLog[]>([]);

const pref = reactive({
  currentDownloadPath: "",
});

const loading = reactive({
  download: false,
});

let offDownload: (() => void) | undefined;
let offErrors: (() => void) | undefined;

const getPreference = async () => {
  try {
    const resp = await PreferenceService.GetPreference();
    if (resp) {
      Object.assign(pref, resp);
    }
  } catch (error) {
    message(error);
  }
};

const startDownload = async () => {
  downloadLogs.value = [];
  loading.download = true;
  try {
    await DownloadService.StartDownload(downloadUrl.value);
    notification("下载成功");
  } catch (error) {
    message(error);
  } finally {
    loading.download = false;
  }
};

onMounted(async () => {
  downloadLogs.value = [];

  await getPreference();

  offDownload = Events.On(Download, (event) => {
    const result = JSON.parse(event.data) as DownloadLog;
    downloadLogs.value.push(result);
  });
  offErrors = Events.On(Errors, (event) => {
    const result = JSON.parse(event.data) as DownloadLog;
    message(result.message);
  });
});

onUnmounted(() => {
  offDownload?.();
  offErrors?.();
});
</script>

<style scoped>

</style>
