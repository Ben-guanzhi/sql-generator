<template>
  <div class="dynamic-render-container">
    <el-header class="header">
      <div class="header-left">动态渲染配置</div>
      <div class="header-right">
        <el-button type="text" @click="goBack">返回</el-button>
      </div>
    </el-header>

    <el-main class="main-content">
      <dynamic-render-config v-model="configItems" />
    </el-main>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import DynamicRenderConfig from '@/components/DynamicRenderConfig.vue'

const router = useRouter()

const configItems = ref([])

const goBack = () => {
  router.back()
}
</script>

<style scoped>
.dynamic-render-container {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.header {
  background-color: #1989fa;
  color: white;
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 20px;
  height: 60px;
}

.header-left {
  font-size: 18px;
  font-weight: 600;
}

.main-content {
  flex: 1;
  padding: 0;
  overflow: auto;
}
</style>
