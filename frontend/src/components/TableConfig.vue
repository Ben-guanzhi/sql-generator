<template>
  <div class="table-relation-config">
    <!-- 已选表区域 -->
    <div class="selected-tables">
      <h3>已选数据表</h3>
      <div class="table-tags">
        <!-- 已选表标签 -->
        <el-tag
            v-for="(table, index) in selectedTables"
            :key="table.name"
            closable
            @close="removeTable(index)"
            style="margin: 0 8px 8px 0"
        >
          {{ getTableChineseName(table.name) }} ({{ table.name }})
          <el-button 
              type="info" 
              size="small" 
              @click.stop="showFieldSelect(table.name)"
              style="margin-left: 8px"
          >
            字段
          </el-button>
        </el-tag>
        <!-- 添加表按钮 -->
        <el-button type="primary" size="small" @click="showTableSelect = true">
          <el-icon><Plus /></el-icon> 选择表
        </el-button>
      </div>
    </div>

    <!-- 字段选择弹窗 -->
    <el-dialog
        :title="`选择 ${getTableChineseName(currentTable)} (${currentTable}) 的字段`"
        v-model="showFieldSelectDialog"
        width="400px"
    >
      <el-checkbox-group v-model="selectedFields[currentTable]">
        <el-checkbox
            v-for="field in getTableFields(currentTable)"
            :key="field.name"
            :value="field.name"
            style="display: block; margin: 8px 0"
        >
          {{ field.chineseName }} ({{ field.name }})
        </el-checkbox>
      </el-checkbox-group>
      <template #footer>
        <el-button @click="showFieldSelectDialog = false">取消</el-button>
        <el-button type="primary" @click="confirmSelectFields">确定</el-button>
      </template>
    </el-dialog>

    <!-- 表选择弹窗 -->
    <el-dialog
        title="选择数据表"
        v-model="showTableSelect"
        width="400px"
    >
      <el-checkbox-group v-model="tableCheckList">
        <el-checkbox
            v-for="table in allTables"
            :key="table.name"
            :value="table.name"
            style="display: block; margin: 8px 0"
        >
          {{ table.chineseName }} ({{ table.name }}) - {{ table.fields.map(f => f.chineseName).join(', ') }}
        </el-checkbox>
      </el-checkbox-group>
      <template #footer>
        <el-button @click="showTableSelect = false">取消</el-button>
        <el-button type="primary" @click="confirmSelectTable">确定</el-button>
      </template>
    </el-dialog>

    <!-- 关联关系配置区域 -->
    <relation-config :relation-list="relationList" :selected-tables="selectedTables"/>

    <!-- SQL预览区域 -->
    <s-q-l-preview :selected-fields="selectedFields" :relation-list="relationList" :selected-tables="selectedTables"/>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import {Delete, Plus} from '@element-plus/icons-vue'
import RelationConfig from "@/components/RelationConfig.vue";
import SQLPreview from "@/components/SQLPreview.vue";

// 模拟所有可选数据表（实际项目可从后端接口获取）
const allTables = ref([
  { 
    name: 'users', 
    chineseName: '用户表',
    fields: [
      { name: 'id', chineseName: '用户ID' },
      { name: 'username', chineseName: '用户名' },
      { name: 'phone', chineseName: '手机号' },
      { name: 'create_time', chineseName: '创建时间' }
    ] 
  },
  { 
    name: 'orders', 
    chineseName: '订单表',
    fields: [
      { name: 'id', chineseName: '订单ID' },
      { name: 'user_id', chineseName: '用户ID' },
      { name: 'product_id', chineseName: '产品ID' },
      { name: 'amount', chineseName: '金额' },
      { name: 'order_time', chineseName: '下单时间' }
    ] 
  },
  { 
    name: 'products', 
    chineseName: '产品表',
    fields: [
      { name: 'id', chineseName: '产品ID' },
      { name: 'name', chineseName: '产品名称' },
      { name: 'price', chineseName: '价格' },
      { name: 'stock', chineseName: '库存' },
      { name: 'category_id', chineseName: '分类ID' }
    ] 
  }
])

// 已选表相关
const showTableSelect = ref(false)
const tableCheckList = ref([])
const selectedTables = ref([])

// 字段选择相关
const showFieldSelectDialog = ref(false)
const currentTable = ref('')
const selectedFields = ref({})

// 关联关系相关
const relationList = ref([])

// SQL执行相关
const showResult = ref(false)
const resultData = ref([])
const resultColumns = ref([])
const resultMessage = ref('')
const resultType = ref('success')

// 确认选择表
const confirmSelectTable = () => {
  // 过滤出选中的表数据
  const selected = allTables.value.filter(table => tableCheckList.value.includes(table.name))
  selectedTables.value = selected
  showTableSelect.value = false

  // 自动初始化第一个关联关系（默认取前两张表）
  if (selected.length >= 2 && relationList.value.length === 0) {
    relationList.value.push({
      leftTable: selected[0].name,
      rightTable: selected[1].name,
      joinType: 'INNER JOIN',
      leftField: '',
      operator: '=',
      rightField: ''
    })
  }
}

// 移除已选表
const removeTable = (index) => {
  const tableName = selectedTables.value[index].name
  selectedTables.value.splice(index, 1)
  // 移除关联关系中包含该表的项
  relationList.value = relationList.value.filter(
      item => item.leftTable !== tableName && item.rightTable !== tableName
  )
}

// 获取指定表的字段列表
const getTableFields = (tableName) => {
  const table = allTables.value.find(item => item.name === tableName)
  return table ? table.fields : []
}

// 获取表的中文名称
const getTableChineseName = (tableName) => {
  const table = allTables.value.find(item => item.name === tableName)
  return table ? table.chineseName : tableName
}

// 获取字段的中文名称
const getFieldChineseName = (tableName, fieldName) => {
  const table = allTables.value.find(item => item.name === tableName)
  if (!table) return fieldName
  const field = table.fields.find(item => item.name === fieldName)
  return field ? field.chineseName : fieldName
}

// 获取结果字段的中文名称（根据字段名推断表名）
const getResultFieldChineseName = (fieldName) => {
  // 遍历所有表，查找包含该字段的表
  for (const table of allTables.value) {
    const field = table.fields.find(f => f.name === fieldName)
    if (field) {
      return field.chineseName
    }
  }
  // 如果没有找到，返回原字段名
  return fieldName
}

// 自动匹配关联字段（如user_id匹配id）
const autoMatchField = (relation) => {
  if (!relation.leftField || !relation.rightTable) return
  // 提取左表字段的核心（如user_id提取id，id保持不变）
  const fieldCore = relation.leftField.includes('_')
      ? relation.leftField.split('_')[1]
      : relation.leftField
  // 查找右表中是否有匹配的字段
  const rightFields = getTableFields(relation.rightTable)
  const matchField = rightFields.find(field => field.name === fieldCore)
  if (matchField) {
    relation.rightField = matchField.name
  }
}

// 添加关联条件
const addRelation = () => {
  relationList.value.push({
    leftTable: selectedTables.value[0].name,
    rightTable: selectedTables.value[1].name,
    joinType: 'INNER JOIN',
    leftField: '',
    operator: '=',
    rightField: ''
  })
}

// 移除关联条件
const removeRelation = (index) => {
  relationList.value.splice(index, 1)
}

// 显示字段选择弹窗
const showFieldSelect = (tableName) => {
  currentTable.value = tableName
  if (!selectedFields.value[tableName]) {
    selectedFields.value[tableName] = []
  }
  showFieldSelectDialog.value = true
}

// 确认选择字段
const confirmSelectFields = () => {
  showFieldSelectDialog.value = false
}

// 判断是否可添加关联条件（表数量足够）
const canAddRelation = computed(() => {
  return selectedTables.value.length >= 2 && relationList.value.length < selectedTables.value.length - 1
})

// 生成SQL语句
const generateSQL = () => {
  if (selectedTables.value.length === 0) return ''

  // 构建SELECT子句
  let selectFields = []
  selectedTables.value.forEach(table => {
    const fields = selectedFields.value[table.name] || []
    if (fields.length > 0) {
      fields.forEach(field => {
        selectFields.push(`${table.name}.${field}`)
      })
    } else {
      selectFields.push(`${table.name}.*`)
    }
  })

  // 基础SQL结构
  let sql = `SELECT ${selectFields.join(', ')} FROM ${selectedTables.value[0].name}`
  // 拼接关联条件
  relationList.value.forEach(relation => {
    if (relation.leftTable && relation.rightTable && relation.leftField && relation.rightField) {
      sql += ` ${relation.joinType} ${relation.rightTable} ON ${relation.leftTable}.${relation.leftField} ${relation.operator} ${relation.rightTable}.${relation.rightField}`
    }
  })
  return sql
}

// 执行SQL
const executeSQL = () => {
  const sql = generateSQL()
  if (!sql) {
    resultMessage.value = 'SQL语句为空，请配置关联关系'
    resultType.value = 'warning'
    showResult.value = true
    return
  }

  // 模拟SQL执行结果
  resultData.value = [
    { id: 1, username: 'user1', order_id: 1, product_name: 'Product A', amount: 100 },
    { id: 2, username: 'user2', order_id: 2, product_name: 'Product B', amount: 200 },
    { id: 3, username: 'user3', order_id: 3, product_name: 'Product C', amount: 300 }
  ]
  resultColumns.value = Object.keys(resultData.value[0])
  resultMessage.value = 'SQL执行成功，共返回3条数据'
  resultType.value = 'success'
  showResult.value = true
}

// 复制SQL
const copySQL = () => {
  const sql = generateSQL()
  if (!sql) {
    resultMessage.value = 'SQL语句为空，请配置关联关系'
    resultType.value = 'warning'
    showResult.value = true
    return
  }

  navigator.clipboard.writeText(sql).then(() => {
    resultMessage.value = 'SQL已复制到剪贴板'
    resultType.value = 'success'
    showResult.value = true
  }).catch(() => {
    resultMessage.value = '复制失败，请手动复制'
    resultType.value = 'error'
    showResult.value = true
  })
}

// 校验SQL
const validateSQL = () => {
  const sql = generateSQL()
  if (!sql) {
    resultMessage.value = 'SQL语句为空，请配置关联关系'
    resultType.value = 'warning'
    showResult.value = true
    return
  }

  // 简单的SQL校验
  if (sql.includes('SELECT') && sql.includes('FROM')) {
    resultMessage.value = 'SQL语句格式正确'
    resultType.value = 'success'
  } else {
    resultMessage.value = 'SQL语句格式错误'
    resultType.value = 'error'
  }
  showResult.value = true
}

// 格式化SQL
const formatSQL = () => {
  const sql = generateSQL()
  if (!sql) {
    resultMessage.value = 'SQL语句为空，请配置关联关系'
    resultType.value = 'warning'
    showResult.value = true
    return
  }

  // 简单的SQL格式化实现
  let formattedSQL = sql
    .replace(/SELECT/g, '\nSELECT ')  // SELECT 前换行
    .replace(/FROM/g, '\nFROM ')      // FROM 前换行
    .replace(/INNER JOIN/g, '\nINNER JOIN ')  // INNER JOIN 前换行
    .replace(/LEFT JOIN/g, '\nLEFT JOIN ')    // LEFT JOIN 前换行
    .replace(/RIGHT JOIN/g, '\nRIGHT JOIN ')  // RIGHT JOIN 前换行
    .replace(/FULL JOIN/g, '\nFULL JOIN ')    // FULL JOIN 前换行
    .replace(/ON/g, '\n  ON ')        // ON 前换行并缩进
    .replace(/,/g, ', ')              // 逗号后加空格
    .trim()                           // 去除首尾空格

  resultMessage.value = 'SQL已格式化'
  resultType.value = 'success'
  showResult.value = true
  
  // 复制格式化后的SQL到剪贴板
  navigator.clipboard.writeText(formattedSQL).catch(() => {
    console.log('复制失败')
  })
}

// 压缩SQL
const minifySQL = () => {
  const sql = generateSQL()
  if (!sql) {
    resultMessage.value = 'SQL语句为空，请配置关联关系'
    resultType.value = 'warning'
    showResult.value = true
    return
  }

  // 简单的SQL压缩实现
  let minifiedSQL = sql
    .replace(/\s+/g, ' ')  // 多个空格替换为单个空格
    .trim()                // 去除首尾空格

  resultMessage.value = 'SQL已压缩'
  resultType.value = 'success'
  showResult.value = true
  
  // 复制压缩后的SQL到剪贴板
  navigator.clipboard.writeText(minifiedSQL).catch(() => {
    console.log('复制失败')
  })
}
</script>

<style scoped>
.table-relation-config {
  padding: 20px;
  max-width: 1000px;
  margin: 0 auto;
}

.selected-tables, .relation-config {
  margin-bottom: 30px;
  padding: 15px;
  border: 1px solid #e6e6e6;
  border-radius: 8px;
}

.table-tags {
  margin-top: 10px;
}

.relation-item {
  padding: 15px;
  border: 1px solid #f0f0f0;
  border-radius: 6px;
  margin-bottom: 10px;
}

.sql-preview {
  margin-top: 20px;
  padding: 10px;
  background-color: #fafafa;
  border-radius: 6px;
}

h3, h4 {
  margin: 0 0 10px 0;
  color: #303133;
}
</style>