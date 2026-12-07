<template>
  <div class="sql-generator-container">
    <!-- 左侧表列表 -->
    <div class="table-list">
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
    </div>

    <!-- 中间配置区 -->
    <div class="config-area">
      <!-- 已选表与关联配置 -->
      <div class="table-relation">
        <h4>表关联配置</h4>
        <div v-for="(relation, index) in tableRelations" :key="index" class="relation-item">
          <div class="table-pair">
            <el-select v-model="relation.leftTable" placeholder="选择左表">
              <el-option v-for="table in selectedTables" :key="table.name" :label="table.label" :value="table.name" />
            </el-select>
            <el-select v-model="relation.joinType" placeholder="关联类型">
              <el-option label="INNER JOIN" value="INNER JOIN" />
              <el-option label="LEFT JOIN" value="LEFT JOIN" />
              <el-option label="RIGHT JOIN" value="RIGHT JOIN" />
            </el-select>
            <el-select v-model="relation.rightTable" placeholder="选择右表">
              <el-option v-for="table in selectedTables" :key="table.name" :label="table.label" :value="table.name" :disabled="relation.leftTable === table.name" />
            </el-select>
          </div>
          <div class="join-condition">
            <el-select v-model="relation.leftField" placeholder="左表字段">
              <el-option v-for="field in getTableFields(relation.leftTable)" :key="field.name" :label="field.label" :value="field.name" />
            </el-select>
            <span>=</span>
            <el-select v-model="relation.rightField" placeholder="右表字段">
              <el-option v-for="field in getTableFields(relation.rightTable)" :key="field.name" :label="field.label" :value="field.name" />
            </el-select>
            <el-button size="small" @click="removeRelation(index)" v-if="tableRelations.length > 1">删除</el-button>
          </div>
        </div>
        <el-button size="small" type="primary" @click="addRelation" :disabled="selectedTables.length < 2">添加关联</el-button>
      </div>

      <!-- 复杂条件配置 -->
      <div class="condition-config">
        <h4>筛选条件</h4>
        <el-form :model="conditionForm" inline>
          <el-form-item label="字段">
            <el-select v-model="conditionForm.field" placeholder="选择字段">
              <el-option v-for="field in allFields" :key="field.key" :label="field.label" :value="field.key" />
            </el-select>
          </el-form-item>
          <el-form-item label="操作符">
            <el-select v-model="conditionForm.operator">
              <el-option label="等于" value="=" />
              <el-option label="大于" value=">" />
              <el-option label="小于" value="<" />
              <el-option label="包含" value="LIKE" />
              <el-option label="不等于" value="!=" />
            </el-select>
          </el-form-item>
          <el-form-item label="值">
            <el-input v-model="conditionForm.value" placeholder="输入值" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="addCondition">添加条件</el-button>
          </el-form-item>
        </el-form>

        <div class="condition-list" v-if="conditions.length > 0">
          <div v-for="(cond, index) in conditions" :key="index" class="condition-item">
            <span>{{ cond.text }}</span>
            <el-button size="mini" @click="removeCondition(index)">删除</el-button>
          </div>
        </div>
      </div>
    </div>

    <!-- 右侧结果区 -->
    <div class="result-area">
      <h3>SQL预览</h3>
      <el-input type="textarea" :value="generatedSQL" :rows="10" readonly />
      <div class="operation-buttons">
        <el-button type="primary" @click="validateSQL">语法校验</el-button>
        <el-button type="success" @click="executeSQL">执行查询</el-button>
        <el-button @click="copySQL">复制SQL</el-button>
      </div>

      <div v-if="validationResult" class="validation-result" :class="validationResult.valid ? 'success' : 'error'">
        {{ validationResult.message }}
      </div>

      <div v-if="executionResult" class="execution-result">
        <h4>查询结果</h4>
        <el-table :data="executionResult.data" border>
          <el-table-column v-for="col in executionResult.columns" :key="col" :label="col" :prop="col" />
        </el-table>
      </div>
    </div>
  </div>
</template>

<script setup>
import {computed, onMounted, reactive, ref} from 'vue'
import {ElMessage} from 'element-plus'
import request from "../utils/request.js";

// 模拟数据库表结构
const tables = ref([
  { name: 'users', label: '用户表', fields: [{ name: 'id', label: '用户ID' }, { name: 'name', label: '用户名' }, { name: 'age', label: '年龄' }] },
  { name: 'orders', label: '订单表', fields: [{ name: 'id', label: '订单ID' }, { name: 'user_id', label: '用户ID' }, { name: 'amount', label: '金额' }] }
])

// 已选表
const selectedTables = ref([])
// 表关联关系
const tableRelations = ref([{ leftTable: '', joinType: 'INNER JOIN', rightTable: '', leftField: '', rightField: '' }])
// 条件表单
const conditionForm = reactive({ field: '', operator: '=', value: '' })
const conditions = ref([])
// 接口返回结果
const validationResult = ref(null)
const executionResult = ref(null)

// 拖拽表到配置区
const handleTableDragStart = (event, table) => {
  if (!selectedTables.value.some(t => t.name === table.name)) {
    selectedTables.value.push(JSON.parse(JSON.stringify(table)))
  }
}

// 获取指定表的字段
const getTableFields = (tableName) => {
  const table = selectedTables.value.find(t => t.name === tableName)
  return table?.fields || []
}

// 所有字段选项（表名.字段名）
const allFields = computed(() => {
  return selectedTables.value.flatMap(table =>
      table.fields.map(field => ({
        key: `${table.name}.${field.name}`,
        label: `${table.label}.${field.label}`
      }))
  )
})

// 添加关联关系
const addRelation = () => {
  tableRelations.value.push({ leftTable: '', joinType: 'INNER JOIN', rightTable: '', leftField: '', rightField: '' })
}

// 删除关联关系
const removeRelation = (index) => {
  tableRelations.value.splice(index, 1)
}

// 添加筛选条件
const addCondition = () => {
  if (!conditionForm.field || !conditionForm.value) return
  const [tableName, fieldName] = conditionForm.field.split('.')
  const table = selectedTables.value.find(t => t.name === tableName)
  const field = table?.fields.find(f => f.name === fieldName)
  const operatorText = { '=': '等于', '>': '大于', '<': '小于', 'LIKE': '包含', '!=': '不等于' }[conditionForm.operator]
  conditions.value.push({
    sql: `${conditionForm.field} ${conditionForm.operator} ${conditionForm.operator === 'LIKE' ? `'%${conditionForm.value}%'` : conditionForm.value}`,
    text: `${field?.label || conditionForm.field} ${operatorText} ${conditionForm.value}`
  })
  // 重置表单
  conditionForm.field = ''
  conditionForm.operator = '='
  conditionForm.value = ''
}

// 删除筛选条件
const removeCondition = (index) => {
  conditions.value.splice(index, 1)
}

// 生成SQL
const generatedSQL = computed(() => {
  if (selectedTables.value.length === 0) return ''

  // SELECT部分
  const selectFields = selectedTables.value.flatMap(table =>
      table.fields.map(field => `${table.name}.${field.name}`)
  ).join(', ')
  let sql = `SELECT ${selectFields}\nFROM ${selectedTables.value[0].name}`

  // JOIN部分
  tableRelations.value.forEach(rel => {
    if (rel.leftTable && rel.rightTable && rel.leftField && rel.rightField) {
      sql += `\n${rel.joinType} ${rel.rightTable} ON ${rel.leftTable}.${rel.leftField} = ${rel.rightTable}.${rel.rightField}`
    }
  })

  // WHERE条件部分
  if (conditions.value.length > 0) {
    sql += `\nWHERE ${conditions.value.map(c => c.sql).join(' AND ')}`
  }
  return sql
})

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

// 对接后端接口：SQL语法校验
const validateSQL = async () => {
  try {
    const res = await request.post('/sql/validate', {
      sql: generatedSQL.value,
      db_type: 'sqlite'
    })
    validationResult.value = res
  } catch (error) {
    validationResult.value = {
      valid: false,
      message: '校验失败：' + (error.response?.data?.message || error.message)
    }
  }
}

// 对接后端接口：执行SQL查询
const executeSQL = async () => {
  try {
    const res = await request.post('/sql/execute', {
      sql: generatedSQL.value,
      db_type: 'sqlite'
    })
    executionResult.value = res
    console.log('res.data', res)
  } catch (error) {
    executionResult.value = {
      columns: [],
      data: []
    }
    validationResult.value = {
      valid: false,
      message: '执行失败：' + (error.response?.data?.message || error.message)
    }
  }
}

// 复制SQL到剪贴板
const copySQL = () => {
  navigator.clipboard.writeText(generatedSQL.value).then(() => {
    ElMessage.success('SQL已复制到剪贴板')
  }).catch(() => {
    ElMessage.error('复制失败')
  })
}
// 初始化
onMounted(() => {
  getTables()
})
</script>

<style scoped>
.sql-generator-container {
  display: flex;
  height: 100vh;
  padding: 20px;
  gap: 20px;
  box-sizing: border-box;
}

.table-list {
  flex: 0 0 200px;
  border-right: 1px solid #e0e0e0;
  padding-right: 20px;
}

.table-item {
  padding: 10px;
  margin-bottom: 10px;
  background-color: #f5f7fa;
  border-radius: 4px;
  cursor: grab;
  transition: all 0.3s ease;
}

.table-item:hover {
  background-color: #e4e7ed;
  transform: translateY(-2px);
}

.config-area {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 30px;
}

.table-relation,
.condition-config {
  background-color: #f5f7fa;
  padding: 20px;
  border-radius: 4px;
}

.relation-item {
  margin-bottom: 20px;
  padding-bottom: 20px;
  border-bottom: 1px solid #e0e0e0;
}

.relation-item:last-child {
  margin-bottom: 0;
  padding-bottom: 0;
  border-bottom: none;
}

.table-pair,
.join-condition {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 10px;
}

.table-pair {
  flex-wrap: wrap;
}

.join-condition {
  margin-left: 20px;
}

.condition-list {
  margin-top: 20px;
}

.condition-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px;
  background-color: #ffffff;
  border-radius: 4px;
  margin-bottom: 10px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.result-area {
  flex: 0 0 500px;
  border-left: 1px solid #e0e0e0;
  padding-left: 20px;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.operation-buttons {
  display: flex;
  gap: 10px;
  margin-top: 10px;
}

.validation-result {
  padding: 10px;
  border-radius: 4px;
  margin-top: 10px;
}

.validation-result.success {
  background-color: #f0f9eb;
  color: #67c23a;
  border: 1px solid #e1f3d8;
}

.validation-result.error {
  background-color: #fef0f0;
  color: #f56c6c;
  border: 1px solid #fde2e2;
}

.execution-result {
  margin-top: 20px;
}

.execution-result h4 {
  margin-bottom: 10px;
}
</style>