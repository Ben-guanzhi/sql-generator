<template>
  <div class="sql-generator-container">
    <!-- 顶部导航 -->
    <el-header class="header">
      <div class="header-left">SQL拖拽生成器</div>
      <div class="header-right">
        <el-button type="text" @click="handleLogout">退出登录</el-button>
      </div>
    </el-header>

    <!-- 主体内容 -->
    <el-container class="main-container">
      <!-- 左侧表列表 -->
      <el-aside width="250px" class="table-list">
        <h3>数据表</h3>
        <div
            v-for="table in tables"
            :key="table.name"
            draggable="true"
            @dragstart="handleTableDragStart($event, table)"
            class="table-item"
        >
          {{ table.label }}
        </div>
      </el-aside>

      <!-- 中间配置区 -->
      <el-container>
        <el-main class="config-area">
          <div class="selected-tables">
            <h4>已选表</h4>
            <!-- 外层放置容器（初始存在，绑定drop事件） -->
            <div
                class="selected-tables-container"
                @drop="handleTableDrop"
                @dragover="allowDrop"
            >
              <!-- 已选表项（循环渲染） -->
              <div
                  v-for="(table, index) in selectedTables"
                  :key="table.name"
                  class="selected-table"
              >
                <div style="display: flex; justify-content: space-between; width: 100%;">
                  <span>{{ table.label }}</span>
                  <el-button size="small" icon="el-icon-close" @click="removeTable(table.name)"></el-button>
                </div>
                <!-- 关联配置（从第二个表开始） -->
                <div v-if="index > 0" class="join-config" style="margin: 8px 0;">
                  <el-select v-model="table.joinType" placeholder="选择关联类型" size="small" style="width: 120px; margin-right: 10px;">
                    <el-option
                        v-for="type in joinTypes"
                        :key="type.value"
                        :label="type.label"
                        :value="type.value"
                    />
                  </el-select>
                  <el-input
                      v-model="table.joinCondition"
                      placeholder="关联条件，例如：users.id = orders.user_id"
                      size="small"
                      style="flex: 1;"
                  />
                </div>
                <div class="table-fields">
                  <span
                      v-for="field in table.fields"
                      :key="field.name"
                      draggable="true"
                      @dragstart="handleFieldDragStart($event, table.name, field)"
                      class="field-item"
                  >
                    {{ field.label }}
                  </span>
                </div>
              </div>
            </div>
          </div>

          <div class="query-config">
            <h4>查询配置</h4>
            <div class="query-fields" @drop="handleFieldDrop" @dragover="allowDrop">
              <span v-for="field in selectedFields" :key="field.key" class="selected-field">
                {{ field.tableLabel }}.{{ field.fieldLabel }}
                <el-button size="mini" icon="el-icon-close" @click="removeField(field.key)"></el-button>
              </span>
            </div>

            <div class="condition-area">
              <label>筛选条件：</label>
              <el-input
                  v-model="conditionText"
                  placeholder="例如：age > 18"
                  style="width: 300px; margin-top: 10px;"
              />
            </div>

            <el-button type="primary" @click="validateSQL" style="margin-top: 10px;">校验SQL</el-button>
          </div>
        </el-main>

        <!-- 右侧SQL结果区 -->
        <el-aside width="500px" class="sql-result">
          <h3>生成的SQL</h3>
          <el-input
              type="textarea"
              :value="generatedSQL"
              readonly
              class="sql-textarea"
              :rows="10"
          />
          <div style="display: flex; gap: 10px; margin-top: 10px;">
            <el-button type="primary" @click="copySQL">复制SQL</el-button>
            <el-button type="success" @click="executeSQL" :loading="isExecuting">执行SQL</el-button>
          </div>
          
          <!-- SQL执行结果 -->
          <div v-if="sqlResults.length > 0" class="sql-results" style="margin-top: 20px;">
            <h4>执行结果</h4>
            <el-table :data="sqlResults" style="width: 100%;">
              <el-table-column
                  v-for="(value, key) in sqlResults[0] || {}"
                  :key="key"
                  :prop="key"
                  :label="key"
              />
            </el-table>
          </div>
        </el-aside>
      </el-container>
    </el-container>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useRouter } from 'vue-router'
import request from '../utils/request'
import { removeToken } from '../utils/auth'

const router = useRouter()
// 模拟数据库表结构（本地兜底，防止后端接口未返回）
const tables = ref([
  {
    name: 'users',
    label: '用户表',
    fields: [
      { name: 'id', label: '用户ID' },
      { name: 'name', label: '用户名' },
      { name: 'age', label: '年龄' },
      { name: 'create_time', label: '创建时间' }
    ]
  },
  {
    name: 'orders',
    label: '订单表',
    fields: [
      { name: 'order_id', label: '订单ID' },
      { name: 'user_id', label: '用户ID' },
      { name: 'amount', label: '订单金额' },
      { name: 'order_time', label: '下单时间' }
    ]
  }
])
const selectedTables = ref([])
const selectedFields = ref([])
const conditionText = ref('')
const sqlResults = ref([])
const isExecuting = ref(false)
let dragData = ref(null)

// 关联类型选项
const joinTypes = [
  { value: 'INNER JOIN', label: 'INNER JOIN' },
  { value: 'LEFT JOIN', label: 'LEFT JOIN' },
  { value: 'RIGHT JOIN', label: 'RIGHT JOIN' },
  { value: 'FULL JOIN', label: 'FULL JOIN' }
]

// 默认关联类型
const defaultJoinType = 'INNER JOIN'

// 退出登录
const handleLogout = () => {
  ElMessageBox.confirm('确定要退出登录吗？', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(() => {
    removeToken()
    router.push('/login')
    ElMessage.success('退出成功')
  })
}

// 获取表结构（优先从后端获取，失败则用本地模拟数据）
const getTables = async () => {
  try {
    const res = await request.get('/tables?db_type=sqlite')
    if (res.data && res.data.length > 0) {
      tables.value = res.data
    }
  } catch (error) {
    console.error('获取表结构失败，使用本地模拟数据:', error)
    ElMessage.warning('获取表结构失败，使用本地模拟数据')
  }
}

// 拖拽表开始
const handleTableDragStart = (event, table) => {
  dragData.value = { type: 'table', data: table }
  event.dataTransfer.effectAllowed = 'copy'
  // 调试：确认拖拽数据赋值成功
  console.log('拖拽表开始:', table)
}

// 拖拽字段开始
const handleFieldDragStart = (event, tableName, field) => {
  const table = tables.value.find(t => t.name === tableName)
  dragData.value = { type: 'field', data: { table, field } }
  event.dataTransfer.effectAllowed = 'copy'
}

// 允许放置
const allowDrop = (event) => {
  event.preventDefault() // 必须阻止默认行为，否则drop事件不会触发
}

// 处理表放置
const handleTableDrop = (event) => {
  event.preventDefault()
  console.log('表放置事件触发:', dragData.value) // 调试：确认事件触发
  if (dragData.value?.type === 'table') {
    const table = dragData.value.data
    if (!selectedTables.value.find(t => t.name === table.name)) {
      const newTable = JSON.parse(JSON.stringify(table))
      // 添加关联类型和关联条件
      newTable.joinType = defaultJoinType
      newTable.joinCondition = selectedTables.value.length > 0 ? `${selectedTables.value[0].name}.id = ${table.name}.user_id` : ''
      selectedTables.value.push(newTable)
      ElMessage.success(`已添加表：${table.label}`)
    } else {
      ElMessage.info(`表 ${table.label} 已存在`)
    }
  }
  dragData.value = null
}

// 处理字段放置
const handleFieldDrop = (event) => {
  event.preventDefault()
  if (dragData.value?.type === 'field') {
    const { table, field } = dragData.value.data
    const key = `${table.name}_${field.name}`
    if (!selectedFields.value.find(f => f.key === key)) {
      selectedFields.value.push({
        key,
        tableName: table.name,
        tableLabel: table.label,
        fieldName: field.name,
        fieldLabel: field.label
      })
    }
  }
  dragData.value = null
}

// 移除表
const removeTable = (tableName) => {
  selectedTables.value = selectedTables.value.filter(t => t.name !== tableName)
  selectedFields.value = selectedFields.value.filter(f => f.tableName !== tableName)
}

// 移除字段
const removeField = (key) => {
  selectedFields.value = selectedFields.value.filter(f => f.key !== key)
}

// 计算生成的SQL
const generatedSQL = computed(() => {
  if (selectedTables.value.length === 0) return ''

  // 生成SELECT部分
  let selectPart = 'SELECT '
  if (selectedFields.value.length > 0) {
    selectPart += selectedFields.value.map(f => `${f.tableName}.${f.fieldName}`).join(', ')
  } else {
    selectPart += selectedTables.value.map(t => `${t.name}.*`).join(', ')
  }

  // 生成FROM部分
  let fromPart = '\nFROM ' + selectedTables.value[0].name
  for (let i = 1; i < selectedTables.value.length; i++) {
    const table = selectedTables.value[i]
    fromPart += `\n${table.joinType} ${table.name} ON ${table.joinCondition}`
  }

  // 生成WHERE部分
  let wherePart = ''
  if (conditionText.value.trim()) {
    wherePart = `\nWHERE ${conditionText.value.trim()}`
  }

  return selectPart + fromPart + wherePart
})

// 复制SQL
const copySQL = () => {
  if (!generatedSQL.value) {
    ElMessage.warning('暂无SQL可复制')
    return
  }
  navigator.clipboard.writeText(generatedSQL.value)
  ElMessage.success('SQL已复制到剪贴板')
}

// 校验SQL
const validateSQL = async () => {
  if (!generatedSQL.value) {
    ElMessage.warning('请先生成SQL')
    return
  }
  try {
    await request.post('/sql/validate', { sql: generatedSQL.value,db_type: 'sqlite' })
    ElMessage.success('SQL语法校验通过')
  } catch (error) {
    console.log(error)
    ElMessage.error('SQL语法校验失败：' + (error?.message || '未知错误'))
    console.error('SQL校验失败:', error)
  }
}

// 执行SQL
const executeSQL = async () => {
  if (!generatedSQL.value) {
    ElMessage.warning('请先生成SQL')
    return
  }
  try {
    isExecuting.value = true
    const res = await request.post('/sql/execute', { sql: generatedSQL.value,db_type: 'sqlite' })
    if (res.data && Array.isArray(res.data)) {
      sqlResults.value = res.data
      ElMessage.success(`SQL执行成功，返回 ${res.data.length} 条记录`)
    } else {
      ElMessage.success('SQL执行成功')
      sqlResults.value = []
    }
  } catch (error) {
    ElMessage.error('SQL执行失败：' + (error?.message || '未知错误'))
    console.error('SQL执行失败:', error)
    sqlResults.value = []
  } finally {
    isExecuting.value = false
  }
}

// 初始化
onMounted(() => {
  getTables()
})
</script>

<style scoped>
.header {
  background-color: #1989fa;
  color: white;
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 20px;
  height: 60px;
}

.main-container {
  height: calc(100vh - 60px);
}

.table-list, .config-area, .sql-result {
  padding: 15px;
  background: #f9f9f9;
  height: 100%;
  overflow: auto;
}

.table-item {
  padding: 8px;
  margin: 5px 0;
  background: #fff;
  border-radius: 4px;
  cursor: move;
  transition: all 0.2s;
}
.table-item:hover {
  background: #e3f2fd;
}

.config-area {
  display: flex;
  gap: 20px;
}

.selected-tables, .query-config {
  flex: 1;
}

/* 表放置容器样式 */
.selected-tables-container {
  min-height: 100px;
  border: 1px dashed #ccc;
  border-radius: 4px;
  padding: 10px;
  margin-bottom: 10px;
  background: #fff;
}

/* 已选表项样式 */
.selected-table {
  background: #f5fafe;
  padding: 10px;
  margin: 8px 0;
  border-radius: 4px;
  border: 1px solid #e3f2fd;
}

.table-fields {
  margin-top: 8px;
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
  width: 100%;
}

.field-item {
  padding: 3px 6px;
  background: #e3f2fd;
  border-radius: 3px;
  cursor: move;
  font-size: 12px;
  transition: all 0.2s;
}
.field-item:hover {
  background: #bbdefb;
}

.query-fields {
  min-height: 60px;
  border: 1px dashed #ccc;
  border-radius: 4px;
  padding: 10px;
  margin: 10px 0;
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  background: #fff;
}

.selected-field {
  background: #fff;
  padding: 5px 8px;
  border-radius: 4px;
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 13px;
  border: 1px solid #e0e0e0;
}

.sql-textarea {
  font-family: monospace;
  font-size: 14px;
}

.sql-result {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
</style>