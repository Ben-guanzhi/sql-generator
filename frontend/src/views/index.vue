<template>
  <div class="app-container">
    <!-- 左侧菜单 -->
    <div class="sidebar">
      <div class="logo">SQL Generator</div>
      <div class="menu-list">
        <router-link to="/index" class="menu-item" :class="{ active: route.path === '/index' }">
          <span class="menu-icon">🏠</span>
          <span class="menu-text">首页</span>
        </router-link>
        <router-link to="/online-config" class="menu-item" :class="{ active: route.path === '/online-config' }">
          <span class="menu-icon">⚙️</span>
          <span class="menu-text">Online配置</span>
        </router-link>
        <router-link to="/user-management" class="menu-item" :class="{ active: route.path === '/user-management' }">
          <span class="menu-icon">👥</span>
          <span class="menu-text">用户管理</span>
        </router-link>
        <router-link to="/dynamic-render" class="menu-item" :class="{ active: route.path === '/dynamic-render' }">
          <span class="menu-icon">🎨</span>
          <span class="menu-text">动态渲染</span>
        </router-link>
      </div>
    </div>
    
    <!-- 主内容区域 -->
    <div class="main-content">
      <!-- 顶部栏 -->
      <div class="top-bar">
        <div class="top-title">{{ getTopTitle() }}</div>
        <div class="user-info">
          <span class="user-name">管理员</span>
          <span class="user-avatar">👤</span>
          <el-dropdown @command="handleUserCommand">
            <span class="user-dropdown">▼</span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="profile">个人资料</el-dropdown-item>
                <el-dropdown-item command="password">修改密码</el-dropdown-item>
                <el-dropdown-item command="logout" divided>退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </div>
      
      <!-- 内容区域 -->
      <div class="content">
        <!-- 首页内容 -->
        <div v-if="route.path === '/index'" class="dashboard">
          <!-- 模拟仪表盘数据 -->
          <div class="dashboard-grid">
            <div class="dashboard-card">
              <div class="card-title">总销售额</div>
              <div class="card-value">¥126,560</div>
              <div class="card-info">周同比 12.00% ↑ 日同比 11.00% ↓</div>
            </div>
            <div class="dashboard-card">
              <div class="card-title">订单量</div>
              <div class="card-value">8,846</div>
              <div class="card-info">日均订单量 1234</div>
            </div>
            <div class="dashboard-card">
              <div class="card-title">支付笔数</div>
              <div class="card-value">6,560</div>
              <div class="card-info">转化率 60%</div>
            </div>
            <div class="dashboard-card">
              <div class="card-title">运营活动效果</div>
              <div class="card-value">78%</div>
              <div class="card-info">周同比 12.00% ↑ 日同比 11.00% ↓</div>
            </div>
          </div>
          
          <!-- 销售趋势图表 -->
          <div class="chart-container">
            <div class="chart-header">
              <div class="chart-title">销售额</div>
              <div class="chart-tabs">
                <span class="chart-tab active">销售趋势</span>
              </div>
              <div class="chart-filters">
                <span class="filter-item active">今日</span>
                <span class="filter-item">本周</span>
                <span class="filter-item">本月</span>
                <span class="filter-item">本年</span>
                <div class="date-range">
                  <span>开始日期</span>
                  <span>结束日期</span>
                </div>
              </div>
            </div>
            <div class="chart-content">
              <!-- 模拟图表 -->
              <div class="mock-chart">
                <div class="chart-bar" style="height: 60%;"></div>
                <div class="chart-bar" style="height: 80%;"></div>
                <div class="chart-bar" style="height: 40%;"></div>
                <div class="chart-bar" style="height: 60%;"></div>
                <div class="chart-bar" style="height: 60%;"></div>
                <div class="chart-bar" style="height: 60%;"></div>
                <div class="chart-bar" style="height: 60%;"></div>
                <div class="chart-bar" style="height: 60%;"></div>
                <div class="chart-bar" style="height: 90%;">
                  <div class="bar-label">9月</div>
                  <div class="bar-value">400</div>
                </div>
                <div class="chart-bar" style="height: 70%;"></div>
                <div class="chart-bar" style="height: 60%;"></div>
                <div class="chart-bar" style="height: 60%;"></div>
              </div>
            </div>
          </div>
          
          <!-- 门店销售排行榜 -->
          <div class="ranking-container">
            <div class="ranking-title">门店销售排行榜</div>
            <div class="ranking-list">
              <div class="ranking-item">
                <div class="rank">1</div>
                <div class="store-name">白鹭岛 1号店</div>
                <div class="sales">1234.56</div>
              </div>
              <div class="ranking-item">
                <div class="rank">2</div>
                <div class="store-name">白鹭岛 2号店</div>
                <div class="sales">1134.56</div>
              </div>
              <div class="ranking-item">
                <div class="rank">3</div>
                <div class="store-name">白鹭岛 3号店</div>
                <div class="sales">1034.56</div>
              </div>
              <div class="ranking-item">
                <div class="rank">4</div>
                <div class="store-name">白鹭岛 4号店</div>
                <div class="sales">934.56</div>
              </div>
              <div class="ranking-item">
                <div class="rank">5</div>
                <div class="store-name">白鹭岛 5号店</div>
                <div class="sales">834.56</div>
              </div>
              <div class="ranking-item">
                <div class="rank">6</div>
                <div class="store-name">白鹭岛 6号店</div>
                <div class="sales">734.56</div>
              </div>
            </div>
          </div>
        </div>
        
        <!-- 在线配置内容 -->
        <div v-else-if="route.path === '/online-config'">
          <TableRelationConfig />
        </div>
        
        <!-- 用户管理内容 -->
        <div v-else-if="route.path === '/user-management'" class="user-management">
          <h3>用户管理</h3>
          <div class="user-table">
            <el-table :data="userList" style="width: 100%">
              <el-table-column prop="id" label="ID" width="80" />
              <el-table-column prop="username" label="用户名" />
              <el-table-column prop="email" label="邮箱" />
              <el-table-column prop="createTime" label="创建时间" />
              <el-table-column label="操作" width="150">
                <template #default="scope">
                  <el-button size="small" type="primary">编辑</el-button>
                  <el-button size="small" type="danger" style="margin-left: 10px">删除</el-button>
                </template>
              </el-table-column>
            </el-table>
          </div>
        </div>
        
        <!-- 动态渲染配置内容 -->
        <div v-else-if="route.path === '/dynamic-render'">
          <DynamicRenderConfig v-model="dynamicConfigItems" />
        </div>
      </div>
    </div>
    
    <!-- 修改密码弹窗 -->
    <el-dialog
      title="修改密码"
      v-model="showPasswordDialog"
      width="400px"
    >
      <el-form :model="passwordForm" :rules="passwordRules" ref="passwordFormRef">
        <el-form-item label="原密码" prop="oldPassword">
          <el-input v-model="passwordForm.oldPassword" type="password" placeholder="请输入原密码" />
        </el-form-item>
        <el-form-item label="新密码" prop="newPassword">
          <el-input v-model="passwordForm.newPassword" type="password" placeholder="请输入新密码" />
        </el-form-item>
        <el-form-item label="确认密码" prop="confirmPassword">
          <el-input v-model="passwordForm.confirmPassword" type="password" placeholder="请确认新密码" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showPasswordDialog = false">取消</el-button>
        <el-button type="primary" @click="handlePasswordSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage, ElDialog, ElForm, ElFormItem, ElInput, ElButton } from 'element-plus'
import TableRelationConfig from '@/components/TableRelationConfig.vue'
import DynamicRenderConfig from '@/components/DynamicRenderConfig.vue'
import { removeToken } from '../utils/auth'

const router = useRouter()
const route = useRoute()

// 顶部标题
const getTopTitle = () => {
  if (route.path === '/index') return '首页'
  if (route.path === '/online-config') return 'Online配置'
  if (route.path === '/user-management') return '用户管理'
  if (route.path === '/dynamic-render') return '动态渲染配置'
  return 'SQL Generator'
}

// 动态渲染配置数据
const dynamicConfigItems = ref([])

// 模拟用户数据
const userList = ref([
  { id: 1, username: 'admin', email: 'admin@example.com', createTime: '2026-03-01 10:00:00' },
  { id: 2, username: 'user1', email: 'user1@example.com', createTime: '2026-03-02 11:00:00' },
  { id: 3, username: 'user2', email: 'user2@example.com', createTime: '2026-03-03 12:00:00' }
])

// 退出登录
const handleLogout = () => {
  removeToken()
  ElMessage.success('退出登录成功')
  router.push('/login')
}

// 用户命令处理
const handleUserCommand = (command) => {
  switch (command) {
    case 'profile':
      ElMessage.info('个人资料功能开发中')
      break
    case 'password':
      showPasswordDialog.value = true
      break
    case 'logout':
      handleLogout()
      break
    default:
      break
  }
}

// 修改密码相关
const showPasswordDialog = ref(false)
const passwordFormRef = ref(null)
const passwordForm = ref({
  oldPassword: '',
  newPassword: '',
  confirmPassword: ''
})

const passwordRules = ref({
  oldPassword: [{ required: true, message: '请输入原密码', trigger: 'blur' }],
  newPassword: [{ required: true, message: '请输入新密码', trigger: 'blur' }],
  confirmPassword: [
    { required: true, message: '请确认新密码', trigger: 'blur' },
    {
      validator: (rule, value, callback) => {
        if (value !== passwordForm.value.newPassword) {
          callback(new Error('两次输入的密码不一致'))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ]
})

const handlePasswordSubmit = () => {
  // 模拟修改密码成功
  ElMessage.success('密码修改成功')
  showPasswordDialog.value = false
  passwordForm.value = {
    oldPassword: '',
    newPassword: '',
    confirmPassword: ''
  }
}
</script>

<style scoped>
.app-container {
  min-height: 100vh;
  background-color: #f5f7fa;
  display: flex;
}

/* 左侧菜单样式 */
.sidebar {
  width: 200px;
  background-color: #fff;
  box-shadow: 2px 0 4px rgba(0, 0, 0, 0.1);
  display: flex;
  flex-direction: column;
  position: fixed;
  top: 0;
  left: 0;
  bottom: 0;
  z-index: 1000;
}

.logo {
  font-size: 18px;
  font-weight: bold;
  color: #409eff;
  padding: 20px;
  border-bottom: 1px solid #e6e6e6;
}

.menu-list {
  flex: 1;
  padding: 20px 0;
}

.menu-item {
  display: flex;
  align-items: center;
  padding: 12px 20px;
  color: #303133;
  text-decoration: none;
  transition: all 0.3s;
  border-left: 3px solid transparent;
}

.menu-item:hover {
  background-color: #ecf5ff;
  color: #409eff;
}

.menu-item.active {
  background-color: #ecf5ff;
  color: #409eff;
  border-left-color: #409eff;
  font-weight: 500;
}

.menu-icon {
  margin-right: 10px;
  font-size: 16px;
}

.menu-text {
  font-size: 14px;
}

/* 主内容区域 */
.main-content {
  flex: 1;
  margin-left: 200px;
  min-height: 100vh;
}

/* 顶部栏样式 */
.top-bar {
  background-color: #fff;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  padding: 0 20px;
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  position: sticky;
  top: 0;
  z-index: 100;
}

.top-title {
  font-size: 16px;
  font-weight: 500;
  color: #303133;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 10px;
}

.user-name {
  font-size: 14px;
  color: #303133;
}

.user-avatar {
  font-size: 18px;
  cursor: pointer;
}

/* 内容区域 */
.content {
  padding: 20px;
  max-width: 1200px;
  margin: 0 auto;
}

/* 仪表盘样式 */
.dashboard {
  margin-bottom: 30px;
}

.dashboard-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
  margin-bottom: 30px;
}

.dashboard-card {
  background-color: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.card-title {
  font-size: 14px;
  color: #909399;
  margin-bottom: 10px;
}

.card-value {
  font-size: 24px;
  font-weight: bold;
  color: #303133;
  margin-bottom: 5px;
}

.card-info {
  font-size: 12px;
  color: #909399;
}

/* 图表容器 */
.chart-container {
  background-color: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  margin-bottom: 30px;
}

.chart-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.chart-title {
  font-size: 16px;
  font-weight: 500;
  color: #303133;
}

.chart-tabs {
  display: flex;
  gap: 10px;
}

.chart-tab {
  padding: 4px 12px;
  border-radius: 16px;
  font-size: 12px;
  cursor: pointer;
  transition: all 0.3s;
}

.chart-tab.active {
  background-color: #ecf5ff;
  color: #409eff;
}

.chart-filters {
  display: flex;
  gap: 10px;
  align-items: center;
}

.filter-item {
  padding: 4px 12px;
  border-radius: 16px;
  font-size: 12px;
  cursor: pointer;
  transition: all 0.3s;
}

.filter-item.active {
  background-color: #ecf5ff;
  color: #409eff;
}

.date-range {
  display: flex;
  gap: 10px;
  font-size: 12px;
  color: #909399;
}

.chart-content {
  height: 300px;
  position: relative;
}

.mock-chart {
  display: flex;
  align-items: flex-end;
  justify-content: space-around;
  height: 100%;
  padding-bottom: 30px;
}

.chart-bar {
  width: 40px;
  background-color: #409eff;
  border-radius: 4px 4px 0 0;
  position: relative;
}

.bar-label {
  position: absolute;
  bottom: -20px;
  left: 50%;
  transform: translateX(-50%);
  font-size: 12px;
  color: #909399;
}

.bar-value {
  position: absolute;
  top: -20px;
  left: 50%;
  transform: translateX(-50%);
  font-size: 12px;
  color: #303133;
}

/* 排行榜样式 */
.ranking-container {
  background-color: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.ranking-title {
  font-size: 16px;
  font-weight: 500;
  color: #303133;
  margin-bottom: 15px;
}

.ranking-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.ranking-item {
  display: flex;
  align-items: center;
  padding: 10px;
  border-radius: 4px;
  transition: background-color 0.3s;
}

.ranking-item:hover {
  background-color: #f5f7fa;
}

.rank {
  width: 30px;
  height: 30px;
  border-radius: 50%;
  background-color: #ecf5ff;
  color: #409eff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 14px;
  font-weight: bold;
  margin-right: 15px;
}

.store-name {
  flex: 1;
  color: #303133;
}

.sales {
  color: #303133;
  font-weight: 500;
}

/* 用户管理样式 */
.user-management {
  background-color: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.user-management h3 {
  margin-bottom: 20px;
  color: #303133;
}

.user-table {
  margin-top: 20px;
}

/* 用户下拉菜单样式 */
.user-dropdown {
  margin-left: 10px;
  cursor: pointer;
  font-size: 12px;
  color: #909399;
  transition: color 0.3s;
}

.user-dropdown:hover {
  color: #409eff;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .sidebar {
    width: 160px;
  }
  
  .main-content {
    margin-left: 160px;
  }
  
  .dashboard-grid {
    grid-template-columns: repeat(2, 1fr);
  }
  
  .menu-text {
    font-size: 13px;
  }
  
  .menu-icon {
    font-size: 14px;
  }
}

@media (max-width: 480px) {
  .sidebar {
    width: 140px;
  }
  
  .main-content {
    margin-left: 140px;
  }
  
  .dashboard-grid {
    grid-template-columns: 1fr;
  }
  
  .content {
    padding: 10px;
  }
  
  .top-bar {
    padding: 0 10px;
  }
  
  .menu-text {
    font-size: 12px;
  }
  
  .logo {
    font-size: 16px;
    padding: 15px;
  }
}
</style>