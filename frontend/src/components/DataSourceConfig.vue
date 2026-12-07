<template>
  <div class="data-source-config">
    <h3>数据源配置</h3>
    
    <!-- 已选表区域 -->
    <div class="selected-tables">
      <h4>已选数据表</h4>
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
          <el-icon>
            <Plus/>
          </el-icon>
          选择表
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

    <!-- 筛选条件配置 -->
    <div class="filter-config" v-if="selectedTables.length > 0">
      <h4>筛选条件配置</h4>
      <div v-if="filterConditions.length === 0" class="condition-box" @click="addFilterCondition">
        <el-icon class="condition-icon">
          <Plus/>
        </el-icon>
        <span style="margin-left: 10px">添加筛选条件</span>
      </div>
      <div v-else class="filter-conditions">
        <div v-for="(condition, index) in filterConditions" :key="index" class="filter-condition-item">
          <el-form :model="condition" label-width="80px" inline>
            <el-form-item label="表">
              <el-select v-model="condition.table" placeholder="选择表">
                <el-option
                    v-for="table in selectedTables"
                    :key="table.name"
                    :label="table.chineseName + ' (' + table.name + ')'
"
                    :value="table.name"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="字段">
              <el-select v-model="condition.field" placeholder="选择字段">
                <el-option
                    v-for="field in getTableFields(condition.table)"
                    :key="field.name"
                    :label="field.chineseName + ' (' + field.name + ')'
"
                    :value="field.name"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="操作符">
              <el-select v-model="condition.operator" placeholder="选择操作符">
                <el-option value="=" label="等于"/>
                <el-option value="!=" label="不等于"/>
                <el-option value=">" label="大于"/>
                <el-option value=">=" label="大于等于"/>
                <el-option value="<" label="小于"/>
                <el-option value="<=" label="小于等于"/>
                <el-option value="LIKE" label="包含"/>
                <el-option value="NOT LIKE" label="不包含"/>
              </el-select>
            </el-form-item>
            <el-form-item label="值">
              <el-input v-model="condition.value" placeholder="输入值"/>
            </el-form-item>
            <el-form-item>
              <el-button type="danger" @click="removeFilterCondition(index)">删除</el-button>
            </el-form-item>
          </el-form>
        </div>
        <el-button type="primary" @click="addFilterCondition" style="margin-top: 10px">
          <el-icon>
            <Plus/>
          </el-icon>
          添加筛选条件
        </el-button>
      </div>
    </div>

    <!-- SQL预览区域 -->
    <s-q-l-preview :selected-fields="selectedFields" :relation-list="relationList" :selected-tables="selectedTables" :filter-conditions="filterConditions"/>
  </div>
</template>

<script setup>
import {ref, defineProps, defineEmits} from 'vue'
import {Plus} from '@element-plus/icons-vue'
import SQLPreview from "@/components/SQLPreview.vue";
import RelationConfig from "@/components/RelationConfig.vue";

// 定义props
const props = defineProps({
  allTables: {
    type: Array,
    default: () => []
  }
})

// 定义emits
const emit = defineEmits(['update:selectedTables', 'update:selectedFields', 'update:relationList', 'update:filterConditions'])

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

// 筛选条件相关
const filterConditions = ref([])

// 确认选择表
const confirmSelectTable = () => {
  // 过滤出选中的表数据
  const selected = props.allTables.filter(table => tableCheckList.value.includes(table.name))
  selectedTables.value = selected
  showTableSelect.value = false

  // 初始化选中字段（默认选择所有字段）
  selected.forEach(table => {
    selectedFields.value[table.name] = table.fields.map(field => field.name)
  })

  // 自动初始化第一个关联关系（默认取前两张表）
  if (selected.length >= 2 && relationList.value.length === 0) {
    relationList.value = [{
      leftTable: selected[0].name,
      rightTable: selected[1].name,
      joinType: 'INNER JOIN',
      leftField: '',
      operator: '=',
      rightField: ''
    }]
  }

  // 触发更新事件
  emit('update:selectedTables', selectedTables.value)
  emit('update:selectedFields', selectedFields.value)
  emit('update:relationList', relationList.value)
}

// 移除已选表
const removeTable = (index) => {
  const tableName = selectedTables.value[index].name
  selectedTables.value.splice(index, 1)
  // 移除关联关系中包含该表的项
  relationList.value = relationList.value.filter(
      item => item.leftTable !== tableName && item.rightTable !== tableName
  )
  // 移除对应的选中字段
  delete selectedFields.value[tableName]

  // 触发更新事件
  emit('update:selectedTables', selectedTables.value)
  emit('update:selectedFields', selectedFields.value)
  emit('update:relationList', relationList.value)
}

// 获取指定表的字段列表
const getTableFields = (tableName) => {
  const table = props.allTables.find(item => item.name === tableName)
  return table ? table.fields : []
}

// 获取表的中文名称
const getTableChineseName = (tableName) => {
  const table = props.allTables.find(item => item.name === tableName)
  return table ? table.chineseName : tableName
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
  emit('update:selectedFields', selectedFields.value)
}

// 筛选条件相关方法
const addFilterCondition = () => {
  filterConditions.value.push({
    table: selectedTables.value.length > 0 ? selectedTables.value[0].name : '',
    field: '',
    operator: '=',
    value: ''
  })
  emit('update:filterConditions', filterConditions.value)
}

const removeFilterCondition = (index) => {
  filterConditions.value.splice(index, 1)
  emit('update:filterConditions', filterConditions.value)
}
</script>

<style scoped>
.data-source-config {
  margin-bottom: 30px;
  padding: 15px;
  border: 1px solid #e6e6e6;
  border-radius: 8px;
  background-color: #fff;
}

/* 已选表样式 */
.selected-tables {
  margin-bottom: 20px;
}

.table-tags {
  margin-top: 10px;
}

/* 关联关系样式 */
.relation-config {
  margin-bottom: 20px;
}

/* 筛选条件配置样式 */
.filter-config {
  margin-top: 20px;
}

.filter-conditions {
  margin-top: 10px;
}

.filter-condition-item {
  padding: 15px;
  border: 1px solid #f0f0f0;
  border-radius: 6px;
  margin-bottom: 10px;
  background-color: #f9f9f9;
}

.filter-condition-item .el-form {
  margin-bottom: 0;
}

.filter-condition-item .el-form-item {
  margin-right: 10px;
}

/* 条件配置样式 */
.conditions {
  margin: 20px 0;
}

.condition-box {
  width: 100%;
  height: 100px;
  background-color: #f5f7fa;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.3s;
}

.condition-box:hover {
  background-color: #ecf5ff;
  border-color: #dcdfe6;
}

.condition-icon {
  font-size: 24px;
  color: #909399;
}

/* 标题样式 */
h3, h4 {
  margin: 0 0 15px 0;
  color: #303133;
}

h4 {
  font-size: 14px;
  font-weight: 500;
  margin-top: 20px;
}
</style>