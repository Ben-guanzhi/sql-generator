<template>
  <div class="sql-preview" v-if="selectedTables.length > 0">
    <h4>SQL预览</h4>
    <el-input
        type="textarea"
        :value="generateSQL()"
        readonly
        :rows="4"
        style="margin-top: 8px"
    />
    <div class="sql-actions" style="margin-top: 10px">
      <el-button type="primary" @click="executeSQL">执行SQL</el-button>
      <el-button type="success" @click="copySQL">复制SQL</el-button>
      <el-button type="info" @click="validateSQL">校验SQL</el-button>
      <el-button type="warning" @click="formatSQL">格式化SQL</el-button>
      <el-button type="danger" @click="minifySQL">压缩SQL</el-button>
      <el-button type="primary" @click="openEditDialog" style="margin-left: 20px">
        编辑配置
      </el-button>
    </div>
  </div>

  <!-- 执行结果区域 -->
  <div class="sql-result" v-if="showResult">
    <h4>执行结果</h4>
    
    <!-- 搜索栏 -->
    <div v-if="tagForm.showSearchBar" class="search-bar" style="margin-bottom: 15px">
      <el-form :inline="true" :model="searchForm" class="demo-form-inline">
        <!-- 根据列配置的搜索项状态渲染搜索条件 -->
        <el-form-item
            v-for="column in columnList"
            :key="column.fieldName"
            v-if="column?.searchable && resultColumns.includes(column.fieldName)"
            :label="getResultFieldChineseName(column.fieldName)"
        >
          <el-input 
              v-model="searchForm[column.fieldName]" 
              :placeholder="`请输入${getResultFieldChineseName(column.fieldName)}`" 
              style="width: 200px" 
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">搜索</el-button>
          <el-button @click="resetSearch">重置</el-button>
        </el-form-item>
      </el-form>
    </div>
    
    <!-- 工具栏 -->
    <div v-if="tagForm.showToolbar" class="toolbar" style="margin-bottom: 15px">
      <el-button type="primary">新增</el-button>
      <el-button type="danger">删除</el-button>
      <el-button type="info">刷新</el-button>
    </div>
    
    <el-table :data="resultData" style="width: 100%" stripe border>
      <!-- 操作列 -->
      <el-table-column v-if="tagForm.showEditForm" label="操作" width="180" fixed="right">
        <template #default="{ row }">
          <el-button size="small" type="primary" @click="handleEdit(row)">编辑</el-button>
          <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
      
      <el-table-column
          v-for="column in resultColumns"
          :key="column"
          :prop="column"
          :label="getResultFieldChineseName(column)"
          min-width="120"
          align="center"
      />
    </el-table>
    
    <!-- 分页栏 -->
    <div v-if="tagForm.showPagination" class="pagination" style="margin-top: 15px; text-align: right">
      <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="total"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
      />
    </div>
    
    <div class="result-info" style="margin-top: 10px">
      <el-alert
          :title="resultMessage"
          :type="resultType"
          show-icon
          :closable="false"
      />
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'

const props = defineProps({
  selectedTables: {
    type: Array,
    required: true
  },
  relationList: {
    type: Array,
    required: true
  },
  selectedFields: {
    type: Object,
    required: true
  },
  filterConditions: {
    type: Array,
    default: () => []
  },
  tagForm: {
    type: Object,
    default: () => ({
      tagName: '',
      tagDescription: '',
      identifierField: '',
      showSearchBar: true,
      showToolbar: false,
      showPagination: true,
      showEditForm: false
    })
  },
  columnList: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['openEdit'])

const showResult = ref(false)
const resultData = ref([])
const resultColumns = ref([])
const resultMessage = ref('')
const resultType = ref('success')

// 分页相关
const currentPage = ref(1)
const pageSize = ref(50)
const total = ref(0)

// 搜索表单
const searchForm = ref({})

const generateSQL = () => {
  if (props.selectedTables.length === 0) return ''

  let selectFields = []
  props.selectedTables.forEach(table => {
    const fields = props.selectedFields[table.name] || []
    if (fields.length > 0) {
      fields.forEach(field => {
        selectFields.push(`${table.name}.${field}`)
      })
    } else {
      selectFields.push(`${table.name}.*`)
    }
  })

  let sql = `SELECT ${selectFields.join(', ')}
             FROM ${props.selectedTables[0].name}`
  props.relationList.forEach(relation => {
    if (relation.leftTable && relation.rightTable && relation.leftField && relation.rightField) {
      sql += ` ${relation.joinType} ${relation.rightTable} ON ${relation.leftTable}.${relation.leftField} ${relation.operator} ${relation.rightTable}.${relation.rightField}`
    }
  })
  
  // 拼接筛选条件
  if (props.filterConditions && props.filterConditions.length > 0) {
    const whereConditions = []
    props.filterConditions.forEach(condition => {
      if (condition.table && condition.field && condition.value) {
        // 处理字符串值的引号
        let value = condition.value
        if (typeof value === 'string' && !value.match(/^\d+$/)) {
          value = `'${value}'`
        }
        whereConditions.push(`${condition.table}.${condition.field} ${condition.operator} ${value}`)
      }
    })
    if (whereConditions.length > 0) {
      sql += ` WHERE ${whereConditions.join(' AND ')}`
    }
  }
  
  return sql
}

const executeSQL = () => {
  const sql = generateSQL()
  if (!sql) {
    resultMessage.value = 'SQL语句为空，请配置关联关系'
    resultType.value = 'warning'
    showResult.value = true
    return
  }

  // 提取实际选择的字段，并根据列配置过滤启用的字段
  const selectedFields = []
  props.selectedTables.forEach(table => {
    const fields = props.selectedFields[table.name] || []
    if (fields.length > 0) {
      fields.forEach(field => {
        // 检查列是否启用
        const columnConfig = (props.columnList || []).find(col => col.fieldName === field)
        if (!columnConfig || columnConfig.enabled !== false) {
          selectedFields.push(field)
        }
      })
    }
  })

  // 根据选择的字段生成模拟数据
  resultData.value = []
  for (let i = 1; i <= 5; i++) {
    const row = {}
    selectedFields.forEach(field => {
      if (field === 'id') {
        row[field] = i
      } else if (field === 'username') {
        row[field] = `user${i}`
      } else if (field === 'phone') {
        row[field] = `1380013800${i}`
      } else if (field === 'create_time') {
        row[field] = new Date().toISOString()
      } else {
        row[field] = `${field}${i}`
      }
    })
    resultData.value.push(row)
  }

  // 使用选择的字段作为列
  resultColumns.value = selectedFields
  total.value = resultData.value.length
  resultMessage.value = `SQL执行成功，共返回${total.value}条数据`
  resultType.value = 'success'
  showResult.value = true
}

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

const validateSQL = () => {
  const sql = generateSQL()
  if (!sql) {
    resultMessage.value = 'SQL语句为空，请配置关联关系'
    resultType.value = 'warning'
    showResult.value = true
    return
  }

  if (sql.includes('SELECT') && sql.includes('FROM')) {
    resultMessage.value = 'SQL语句格式正确'
    resultType.value = 'success'
  } else {
    resultMessage.value = 'SQL语句格式错误'
    resultType.value = 'error'
  }
  showResult.value = true
}

const formatSQL = () => {
  const sql = generateSQL()
  if (!sql) {
    resultMessage.value = 'SQL语句为空，请配置关联关系'
    resultType.value = 'warning'
    showResult.value = true
    return
  }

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

  navigator.clipboard.writeText(formattedSQL).catch(() => {
    console.log('复制失败')
  })
}

const minifySQL = () => {
  const sql = generateSQL()
  if (!sql) {
    resultMessage.value = 'SQL语句为空，请配置关联关系'
    resultType.value = 'warning'
    showResult.value = true
    return
  }

  let minifiedSQL = sql
      .replace(/\s+/g, ' ')  // 多个空格替换为单个空格
      .trim()                // 去除首尾空格

  resultMessage.value = 'SQL已压缩'
  resultType.value = 'success'
  showResult.value = true

  navigator.clipboard.writeText(minifiedSQL).catch(() => {
    console.log('复制失败')
  })
}

const openEditDialog = () => {
  emit('openEdit')
}

const getResultFieldChineseName = (fieldName) => {
  // 遍历所有表，查找包含该字段的表
  for (const table of props.selectedTables) {
    const field = table.fields.find(f => f.name === fieldName)
    if (field) {
      return field.chineseName
    }
  }
  return fieldName
}

// 搜索方法
const handleSearch = () => {
  // 这里可以实现搜索逻辑
  const searchConditions = Object.entries(searchForm.value).filter(([key, value]) => value)
  resultMessage.value = `搜索条件: ${JSON.stringify(searchConditions)}`
  resultType.value = 'info'
}

// 重置搜索
const resetSearch = () => {
  // 重置所有搜索字段
  Object.keys(searchForm.value).forEach(key => {
    searchForm.value[key] = ''
  })
  resultMessage.value = '搜索已重置'
  resultType.value = 'info'
}

// 分页大小变化
const handleSizeChange = (size) => {
  pageSize.value = size
  resultMessage.value = `每页显示 ${size} 条数据`
  resultType.value = 'info'
}

// 页码变化
const handleCurrentChange = (current) => {
  currentPage.value = current
  resultMessage.value = `当前页码: ${current}`
  resultType.value = 'info'
}

// 编辑操作
const handleEdit = (row) => {
  resultMessage.value = `编辑数据: ${JSON.stringify(row)}`
  resultType.value = 'info'
}

// 删除操作
const handleDelete = (row) => {
  resultMessage.value = `删除数据: ${JSON.stringify(row)}`
  resultType.value = 'info'
}
</script>

<style scoped>
.sql-preview {
  margin-top: 20px;
  padding: 10px;
  background-color: #fafafa;
  border-radius: 6px;
}

.sql-actions {
  display: flex;
  gap: 10px;
}

.sql-result {
  margin-top: 20px;
  padding: 15px;
  border: 1px solid #e6e6e6;
  border-radius: 6px;
}

h4 {
  margin: 0 0 10px 0;
  color: #303133;
  font-size: 14px;
  font-weight: 500;
}
</style>