<template>
  <div class="flex h-screen bg-gray-50">
    <!-- 左侧菜单栏 -->
    <div class="w-60 bg-gradient-to-b from-gray-900 text-white flex flex-col">
      <!-- 顶部Logo区域 -->
      <div class="p-6 border-b border-gray-800">
        <div class="flex items-center space-x-3">
          <div class="bg-gradient-to-r to-purple-600 rounded-lg flex items-center justify-center">
            <el-image :src="appLogo"></el-image>
          </div>
        </div>
      </div>

      <!-- 菜单项 -->
      <div class="flex-1 p-4">
        <div
          class="flex items-center space-x-3 p-3 rounded-lg mb-2 cursor-pointer transition-all duration-200"
          :class="activeMenu === 'home' ? 'bg-gray-800 text-blue-400' : 'hover:bg-gray-800'"
          @click="activeMenu = 'home'"
        >
          <i class="el-icon-house text-lg"></i>
          <span class="font-medium">首页</span>
        </div>

        <div
          class="flex items-center space-x-3 p-3 rounded-lg cursor-pointer transition-all duration-200"
          :class="activeMenu === 'settings' ? 'bg-gray-800 text-blue-400' : 'hover:bg-gray-800'"
          @click="activeMenu = 'settings'"
        >
          <i class="el-icon-setting text-lg"></i>
          <span class="font-medium">设置</span>
        </div>
      </div>
    </div>

    <!-- 右侧内容区域 -->
    <div class="flex-1 flex flex-col">
      <!-- 顶部栏 -->
      <div class="h-16 bg-white border-b border-gray-200 px-6 flex items-center justify-between">
        <div>
          <h2 class="text-xl font-semibold text-gray-800">
            {{ activeMenu === 'home' ? '首页' : '设置' }}
          </h2>
          <p class="text-sm text-gray-500 mt-1">
            {{ activeMenu === 'home' ? '下载文件管理' : '系统参数配置' }}
          </p>
        </div>

        <div class="flex items-center space-x-4">
          <div class="text-right">
            <p class="text-sm font-medium text-gray-700">系统状态</p>
            <p class="text-xs text-green-600">运行正常</p>
          </div>
          <el-button type="info" size="small" plain>
            <i class="el-icon-user mr-2"></i>
            用户
          </el-button>
        </div>
      </div>

      <!-- 内容区域 -->
      <div class="flex-1 p-6 overflow-auto">
        <!-- 首页内容 -->
        <div v-if="activeMenu === 'home'" class="space-y-6">
          <!-- 当前保存路径卡片 -->
          <el-card shadow="hover" class="border-0">
            <template #header>
              <div class="flex items-center">
                <i class="el-icon-folder text-blue-500 text-lg mr-3"></i>
                <span class="font-medium text-gray-800">当前保存路径</span>
              </div>
            </template>
            <div class="bg-gray-50 p-4 rounded-lg">
              <div class="flex items-center">
                <i class="el-icon-folder-opened text-gray-500 mr-3 text-xl"></i>
                <span class="text-gray-700 font-mono">{{ currentPath }}</span>
              </div>
            </div>
          </el-card>

          <!-- 下载地址卡片 -->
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
                  placeholder="请输入要下载的文件地址 (支持 HTTP/HTTPS/FTP)"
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
                  :icon="Download"
                  :loading="isDownloading"
                  @click="startDownload"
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

          <!-- 下载日志卡片 -->
          <el-card shadow="hover" class="border-0">
            <template #header>
              <div class="flex items-center justify-between">
                <div class="flex items-center">
                  <i class="el-icon-document text-purple-500 text-lg mr-3"></i>
                  <span class="font-medium text-gray-800">下载日志</span>
                </div>
                <div class="flex space-x-2">
                  <el-button size="small" :icon="Refresh" @click="clearLogs">清空日志</el-button>
                  <el-button size="small" :icon="Download" @click="exportLogs">导出日志</el-button>
                </div>
              </div>
            </template>

            <div class="bg-gray-50 rounded-lg p-4">
              <div
                v-if="downloadLogs.length === 0"
                class="text-center py-8 text-gray-400"
              >
                <i class="el-icon-document text-4xl mb-3 opacity-30"></i>
                <p>暂无下载记录</p>
              </div>

              <div v-else class="space-y-3">
                <div
                  v-for="(log, index) in downloadLogs"
                  :key="index"
                  class="flex items-start p-3 bg-white rounded-lg border border-gray-100 hover:border-blue-200 transition-colors"
                >
                  <i
                    class="mt-1 mr-3"
                    :class="log.type === 'success' ? 'el-icon-success text-green-500' :
                           log.type === 'error' ? 'el-icon-error text-red-500' :
                           'el-icon-info text-blue-500'"
                  ></i>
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

        <!-- 设置页面内容 -->
        <div v-else class="space-y-6">
          <!-- 保存路径设置 -->
          <el-card shadow="hover" class="border-0">
            <template #header>
              <div class="flex items-center">
                <i class="el-icon-folder-checked text-blue-500 text-lg mr-3"></i>
                <span class="font-medium text-gray-800">保存路径设置</span>
              </div>
            </template>

            <div class="space-y-4">
              <div class="flex items-center space-x-3">
                <el-input
                  v-model="settings.savePath"
                  placeholder="请选择保存目录"
                  readonly
                  size="large"
                />
                <el-button
                  type="primary"
                  :icon="FolderOpened"
                  @click="selectFolder"
                  size="large"
                >
                  选择文件夹
                </el-button>
              </div>

              <div class="text-sm text-gray-500 bg-blue-50 p-3 rounded-lg">
                <div class="flex items-start">
                  <i class="el-icon-warning text-blue-400 mt-0.5 mr-2"></i>
                  <div>
                    <p class="font-medium mb-1">路径说明：</p>
                    <p>请确保所选目录有写入权限，建议使用独立文件夹管理下载文件</p>
                  </div>
                </div>
              </div>
            </div>
          </el-card>

          <!-- 下载并发设置 -->
          <el-card shadow="hover" class="border-0">
            <template #header>
              <div class="flex items-center">
                <i class="el-icon-set-up text-green-500 text-lg mr-3"></i>
                <span class="font-medium text-gray-800">同时最大下载数</span>
              </div>
            </template>

            <div class="space-y-6">
              <div>
                <el-input-number
                  v-model="settings.maxDownloads"
                  :min="1"
                  :max="10"
                  :step="1"
                  size="large"
                  controls-position="right"
                />
              </div>

              <div class="flex items-center space-x-4">
                <div class="flex-1">
                  <el-slider
                    v-model="settings.maxDownloads"
                    :min="1"
                    :max="10"
                    :step="1"
                    show-stops
                    show-input
                  />
                </div>
              </div>

              <div class="text-sm text-gray-500 flex items-center">
                <i class="el-icon-data-analysis mr-2"></i>
                当前设置：最多同时进行 {{ settings.maxDownloads }} 个下载任务
              </div>
            </div>
          </el-card>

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
                  <p class="font-medium text-gray-800">启用代理</p>
                  <p class="text-sm text-gray-500 mt-1">通过代理服务器进行网络连接</p>
                </div>
                <el-switch
                  v-model="settings.useProxy"
                  active-text="开启"
                  inactive-text="关闭"
                  size="large"
                />
              </div>

              <div class="space-y-3" :class="{ 'opacity-50': !settings.useProxy }">
                <el-input
                  v-model="settings.proxyUrl"
                  placeholder="请输入代理地址 (例如: http://127.0.0.1:7890)"
                  size="large"
                  :disabled="!settings.useProxy"
                >
                  <template #prepend>
                    <span class="text-gray-500">代理地址:</span>
                  </template>
                </el-input>

                <div class="text-sm text-gray-500 bg-gray-50 p-3 rounded-lg">
                  <div class="flex items-start">
                    <i class="el-icon-info text-gray-400 mt-0.5 mr-2"></i>
                    <div>
                      <p class="font-medium mb-1">代理配置说明：</p>
                      <p>支持 HTTP/HTTPS/SOCKS5 代理协议，格式为：协议://地址:端口</p>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </el-card>

          <!-- 操作按钮 -->
          <div class="flex justify-end space-x-4 pt-4 border-t border-gray-200">
            <el-button size="large" @click="resetSettings">恢复默认</el-button>
            <el-button type="primary" size="large" @click="saveSettings">保存设置</el-button>
          </div>
        </div>
      </div>

      <!-- 底部状态栏 -->
      <div class="h-12 bg-white border-t border-gray-200 px-6 flex items-center justify-between text-sm text-gray-500">
        <div class="flex items-center space-x-4">
          <div class="flex items-center">
            <i class="el-icon-folder-opened mr-2"></i>
            <span>当前任务: 0</span>
          </div>
          <div class="flex items-center">
            <i class="el-icon-download mr-2"></i>
            <span>下载速度: 0 KB/s</span>
          </div>
        </div>

        <div class="flex items-center space-x-4">
          <div class="flex items-center">
            <i class="el-icon-cpu mr-2"></i>
            <span>内存占用: 128 MB</span>
          </div>
          <div class="flex items-center">
            <i class="el-icon-time mr-2"></i>
            <span>运行时间: 2小时15分</span>
          </div>
        </div>
      </div>
    </div>
  </div>
  <router-view></router-view>
</template>

<script setup lang="ts">
import {reactive, ref} from 'vue'
import {Download, FolderOpened, Refresh} from '@element-plus/icons-vue'
import appLogo from "@/assets/images/appicon.png"

// 菜单状态
const activeMenu = ref('home')

// 首页数据
const currentPath = ref('/Users/Downloads')
const downloadUrl = ref('')
const isDownloading = ref(false)
const downloadLogs = ref([
  {
    type: 'info',
    title: '初始化完成',
    message: '下载助手已准备就绪，可以开始下载任务',
    time: '10:30:25'
  },
  {
    type: 'success',
    title: '初始化完成',
    message: '下载助手已准备就绪，可以开始下载任务',
    time: '10:30:25'
  },
  {
    type: 'error',
    title: '初始化完成',
    message: '下载助手已准备就绪，可以开始下载任务',
    time: '10:30:25'
  }
])

// 设置数据
const settings = reactive({
  savePath: '/Users/Downloads',
  maxDownloads: 3,
  useProxy: false,
  proxyUrl: 'http://127.0.0.1:7890'
})

// 开始下载
const startDownload = () => {
  if (!downloadUrl.value) {
    ElMessage.warning('请输入下载地址')
    return
  }

  isDownloading.value = true

  // 添加下载日志
  downloadLogs.value.unshift({
    type: 'success',
    title: '开始下载任务',
    message: `开始下载: ${downloadUrl.value}`,
    time: new Date().toLocaleTimeString()
  })

  // 模拟下载
  setTimeout(() => {
    isDownloading.value = false
    downloadLogs.value.unshift({
      type: 'success',
      title: '下载完成',
      message: '文件下载成功，已保存到指定目录',
      time: new Date().toLocaleTimeString()
    })

    ElMessage.success('下载任务已开始')
  }, 1500)
}

// 清空日志
const clearLogs = () => {
  downloadLogs.value = []
  ElMessage.success('日志已清空')
}

// 导出日志
const exportLogs = () => {
  ElMessage.info('日志导出功能开发中')
}

// 选择文件夹
const selectFolder = () => {
  // 这里应该是实际的文件夹选择逻辑
  ElMessage.info('文件夹选择功能（需使用系统API）')
}

// 恢复默认设置
const resetSettings = () => {
  Object.assign(settings, {
    savePath: '/Users/Downloads',
    maxDownloads: 3,
    useProxy: false,
    proxyUrl: 'http://127.0.0.1:7890'
  })
  ElMessage.success('已恢复默认设置')
}

// 保存设置
const saveSettings = () => {
  // 这里应该将设置保存到本地存储或后端
  ElMessage.success('设置已保存')
}
</script>

<style>
/* 移除默认浏览器样式 */
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

/* 设置滚动条样式 */
::-webkit-scrollbar {
  width: 6px;
  height: 6px;
}

::-webkit-scrollbar-track {
  background: #f1f1f1;
  border-radius: 3px;
}

::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 3px;
}

::-webkit-scrollbar-thumb:hover {
  background: #a1a1a1;
}
</style>
