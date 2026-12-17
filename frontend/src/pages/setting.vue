<script setup lang="ts">
import { onMounted, reactive } from "vue";

import { PreferenceService } from "../../bindings/github.com/caiknife/misty-camp/backend/services";
import type { Preference } from "../../bindings/github.com/caiknife/misty-camp/backend/types/models";
import { message, notification } from "@/utils/message";

const pref = reactive<Preference>({
  currentDownloadPath: "",
  maxDownloads: 10,
  useProxy: false,
  proxyUrl: "",
});

const loading = reactive({
  savePref: false,
});

const selectDownloadPath = async () => {
  try {
    const path = await PreferenceService.SelectDownloadPath();
    pref.currentDownloadPath = path ? path : pref.currentDownloadPath;
  } catch (error) {
    message(error);
  }
};

const defaultPreference = async () => {
  loading.savePref = true;
  try {
    await PreferenceService.DefaultPreference();
    await getPreference();
    notification("配置还原成功");
  } catch (error) {
    message(error);
  } finally {
    loading.savePref = false;
  }
};

const savePreference = async () => {
  loading.savePref = true;
  try {
    await PreferenceService.SavePreference(pref);
    notification("配置保存成功");
  } catch (error) {
    message(error);
  } finally {
    loading.savePref = false;
  }
};

const getPreference = async () => {
  loading.savePref = true;
  try {
    const resp = await PreferenceService.GetPreference();
    if (resp) {
      Object.assign(pref, resp);
    }
  } catch (error) {
    message(error);
  } finally {
    loading.savePref = false;
  }
};

onMounted(async () => {
  await getPreference();
});
</script>

<template>
  <div class="flex-1 p-6 overflow-auto">
    <el-card shadow="hover" class="border-0">
      <template #header>
        <div class="flex items-center">
          <i class="el-icon-folder-checked text-blue-500 text-lg mr-3"></i>
          <span class="font-medium text-gray-800">下载路径设置</span>
        </div>
      </template>

      <div class="space-y-4">
        <div class="flex items-center space-x-3">
          <el-input
            v-model="pref.currentDownloadPath"
            placeholder="请选择下载路径"
            readonly
            size="large"
          />
          <el-button
            type="primary"
            icon="FolderOpened"
            @click="selectDownloadPath()"
            size="large"
          >
            选择文件夹
          </el-button>
        </div>

        <div class="text-sm text-gray-500 bg-blue-50 p-3 rounded-lg">
          <div class="flex items-start">
            <i class="el-icon-warning text-blue-400 mt-0.5 mr-2"></i>
            <div>
              <p>请确保所选目录有写入权限，建议使用独立文件夹管理下载文件</p>
            </div>
          </div>
        </div>
      </div>
    </el-card>
    <el-divider></el-divider>
    <!-- 下载并发设置 -->
    <el-card shadow="hover" class="border-0">
      <template #header>
        <div class="flex items-center">
          <i class="el-icon-set-up text-green-500 text-lg mr-3"></i>
          <span class="font-medium text-gray-800">同时最大下载数</span>
        </div>
      </template>

      <div class="space-y-6">
        <div class="flex items-center space-x-4">
          <div class="flex-1">
            <el-slider
              v-model="pref.maxDownloads"
              :min="1"
              :max="10"
              :step="1"
              show-stops
              show-input
            />
          </div>
        </div>
        <div class="text-sm text-gray-500 bg-blue-50 p-3 rounded-lg">
          <div class="flex items-start">
            <i class="el-icon-warning text-blue-400 mt-0.5 mr-2"></i>
            <div>
              <p>当前设置：最多同时进行 {{ pref.maxDownloads }} 个下载任务</p>
            </div>
          </div>
        </div>
      </div>
    </el-card>
    <el-divider></el-divider>
    <!-- 代理设置 -->
    <el-card shadow="hover" class="border-0">
      <template #header>
        <div class="flex items-center">
          <i class="el-icon-connection text-purple-500 text-lg mr-3"></i>
          <span class="font-medium text-gray-800">代理设置</span>
        </div>
      </template>

      <div class="space-y-4">
        <div class="flex items-center justify-between p-4 bg-gray-50 rounded-lg">
          <div>
            <p class="text-sm text-gray-500 mt-1">启用代理，通过代理服务器进行网络连接</p>
          </div>
          <el-switch
            v-model="pref.useProxy"
            active-text="开启"
            inactive-text="关闭"
            size="large"
          />
        </div>

        <div class="space-y-3" :class="{ 'opacity-50': !pref.useProxy }">
          <el-input
            v-model="pref.proxyUrl"
            placeholder="请输入代理地址 (例如: http://127.0.0.1:7890)"
            size="large"
            :disabled="!pref.useProxy"
          >
            <template #prepend>
              <span class="text-gray-500">代理地址:</span>
            </template>
          </el-input>
          <div class="text-sm text-gray-500 bg-gray-50 p-3 rounded-lg">
            <div class="flex items-start">
              <i class="el-icon-info text-gray-400 mt-0.5 mr-2"></i>
              <div>
                <p>支持 HTTP/HTTPS/SOCKS5 代理协议，格式为：协议://地址:端口</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </el-card>

    <!-- 操作按钮 -->
    <div class="flex justify-end space-x-4 pt-4 border-t border-gray-200">
      <el-button v-loading="loading.savePref" size="large" @click="defaultPreference()">恢复默认</el-button>
      <el-button v-loading="loading.savePref" type="primary" size="large" @click="savePreference()">保存设置</el-button>
    </div>
  </div>
</template>

<style scoped>

</style>
