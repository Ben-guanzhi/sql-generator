<template>
  <div class="table-relation-config">
    <!-- 标签配置、列配置和数据源配置标签页 -->
    <el-tabs v-model="activeTab">
      <!-- 数据源配置 -->
      <el-tab-pane label="数据源配置" name="dataSourceConfig">
        <data-source-config
            :all-tables="allTables"
            v-model:selectedTables="selectedTables"
            v-model:selectedFields="selectedFields"
            v-model:relationList="relationList"
            v-model:filterConditions="filterConditions"
            @update:selectedFields="handleSelectedFieldsChange"
        />
      </el-tab-pane>
      <!-- 标签配置 -->
      <el-tab-pane label="标签配置" name="tagConfig">
        <!-- 基础配置 -->
        <tag-config :tag-form="tagForm" :all-fields="getAllFields()"/>
      </el-tab-pane>

      <!-- 列配置 -->
      <el-tab-pane label="列配置" name="columnConfig">
        <column-config :column-list="columnList"/>
      </el-tab-pane>
    </el-tabs>

    <!-- 编辑弹窗 -->
    <el-dialog
        title="编辑配置"
        v-model="showEditDialog"
        width="800px"
    >
      <div class="edit-dialog-content">
        <!-- 标签配置和列配置标签页 -->
        <el-tabs v-model="editActiveTab">
          <!-- 标签配置 -->
          <el-tab-pane label="标签配置" name="editTagConfig">
            <!-- 基础配置 -->
            <div class="base-config">
              <h3>基础配置</h3>
              <el-form :model="editTagForm" label-width="120px">
                <el-form-item label="标签名称" required>
                  <el-input v-model="editTagForm.tagName" placeholder="请输入标签名称"/>
                </el-form-item>
                <el-form-item label="标签描述" required>
                  <el-input v-model="editTagForm.tagDescription" placeholder="请输入标签描述"/>
                </el-form-item>
                <el-form-item label="标识字段" required>
                  <el-select v-model="editTagForm.identifierField" placeholder="请选择标识字段">
                    <el-option
                        v-for="field in getAllFields()"
                        :key="field.name"
                        :label="field.chineseName + ' (' + field.name + ')'"
                        :value="field.name"
                    />
                  </el-select>
                </el-form-item>
                <el-form-item>
                  <el-checkbox v-model="editTagForm.showSearchBar">显示搜索栏</el-checkbox>
                  <el-checkbox v-model="editTagForm.showToolbar" style="margin-left: 20px">显示工具栏</el-checkbox>
                  <el-checkbox v-model="editTagForm.showPagination" style="margin-left: 20px">显示分页栏</el-checkbox>
                  <el-checkbox v-model="editTagForm.showEditForm" style="margin-left: 20px">显示编辑表单</el-checkbox>
                </el-form-item>
              </el-form>
            </div>
          </el-tab-pane>

          <!-- 列配置 -->
          <el-tab-pane label="列配置" name="editColumnConfig">
            <!-- 列编辑表格 -->
            <el-table
                :data="editColumnList"
                style="width: 100%"
                row-key="fieldName"
            >
              <el-table-column type="selection" width="55"/>
              <el-table-column type="index" label="序号" width="80"/>
              <el-table-column prop="fieldName" label="字段名称" width="150"/>
              <el-table-column prop="fieldDescription" label="字段描述" width="200"/>
              <el-table-column label="启用" width="80">
                <template #default="{ row }">
                  <el-switch v-model="row.enabled"/>
                </template>
              </el-table-column>
              <el-table-column label="搜索项" width="80">
                <template #default="{ row }">
                  <el-switch v-model="row.searchable"/>
                </template>
              </el-table-column>
              <el-table-column label="表单项" width="80">
                <template #default="{ row }">
                  <el-switch v-model="row.formItem"/>
                </template>
              </el-table-column>
            </el-table>
          </el-tab-pane>
        </el-tabs>

        <!-- 表单设计器按钮 -->
        <div class="form-designer-btn" style="margin-top: 20px">
          <el-button type="primary" @click="showFormDesignerDialog = true">
            表单设计器
          </el-button>
        </div>
      </div>
      <template #footer>
        <el-button @click="showEditDialog = false">取消</el-button>
        <el-button type="primary" @click="saveEdit">保存</el-button>
      </template>
    </el-dialog>

    <!-- 表单设计器弹窗 -->
    <el-dialog
        title="表单设计器"
        v-model="showFormDesignerDialog"
        width="900px"
        height="600px"
    >
      <div class="form-designer-content">
        <!-- 表单设计器内容 -->
        <div class="designer-panel">
          <h4>表单设计器</h4>
          <div class="designer-tools">
            <el-button size="small" @click="addFormField('text')">添加文本框</el-button>
            <el-button size="small" @click="addFormField('select')">添加下拉框</el-button>
            <el-button size="small" @click="addFormField('date')">添加日期选择器</el-button>
            <el-button size="small" @click="addFormField('checkbox')">添加复选框</el-button>
            <el-button size="small" @click="addFormField('radio')">添加单选框</el-button>
          </div>
          <div class="designer-canvas" style="height: 400px; border: 1px solid #e6e6e6; margin-top: 20px; padding: 20px;">
            <div v-if="formDesign.fields.length === 0">
              <p>点击上方按钮添加表单字段</p>
            </div>
            <div v-else>
              <div 
                v-for="(field, index) in formDesign.fields" 
                :key="index"
                class="form-field-item"
                style="margin-bottom: 15px; padding: 10px; border: 1px solid #e6e6e6; border-radius: 4px;"
              >
                <div style="display: flex; justify-content: space-between; align-items: center;">
                  <span>{{ getFieldTypeName(field.type) }}: {{ field.label }}</span>
                  <el-button size="small" type="danger" @click="removeFormField(index)">
                    删除
                  </el-button>
                </div>
                <el-form :model="field" label-width="100px" style="margin-top: 10px;">
                  <el-form-item label="字段标签">
                    <el-input v-model="field.label" placeholder="请输入字段标签"/>
                  </el-form-item>
                  <el-form-item label="字段名称">
                    <el-input v-model="field.name" placeholder="请输入字段名称"/>
                  </el-form-item>
                  <el-form-item label="是否必填">
                    <el-switch v-model="field.required"/>
                  </el-form-item>
                  <el-form-item v-if="field.type === 'select'" label="选项">
                    <el-input v-model="field.options" placeholder="请输入选项，用逗号分隔"/>
                  </el-form-item>
                </el-form>
              </div>
            </div>
          </div>
        </div>
      </div>
      <template #footer>
        <el-button @click="showFormDesignerDialog = false">取消</el-button>
        <el-button type="primary" @click="saveFormDesign">保存表单设计</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import {ref} from 'vue'
import TagConfig from "@/components/TagConfig.vue";
import ColumnConfig from "@/components/ColumnConfig.vue";
import DataSourceConfig from "@/components/DataSourceConfig.vue";


// 模拟所有可选数据表（实际项目可从后端接口获取）
const allTables = ref([
  {
    name: 'users',
    chineseName: '用户表',
    fields: [
      {name: 'id', chineseName: '用户ID'},
      {name: 'username', chineseName: '用户名'},
      {name: 'phone', chineseName: '手机号'},
      {name: 'create_time', chineseName: '创建时间'}
    ]
  },
  {
    name: 'orders',
    chineseName: '订单表',
    fields: [
      {name: 'id', chineseName: '订单ID'},
      {name: 'user_id', chineseName: '用户ID'},
      {name: 'product_id', chineseName: '产品ID'},
      {name: 'amount', chineseName: '金额'},
      {name: 'order_time', chineseName: '下单时间'}
    ]
  },
  {
    name: 'products',
    chineseName: '产品表',
    fields: [
      {name: 'id', chineseName: '产品ID'},
      {name: 'name', chineseName: '产品名称'},
      {name: 'price', chineseName: '价格'},
      {name: 'stock', chineseName: '库存'},
      {name: 'category_id', chineseName: '分类ID'}
    ]
  }
])

// 标签页管理
const activeTab = ref('dataSourceConfig')

// vxe-grid 引用
const gridRef = ref()

// 标签配置相关
const tagForm = ref({
  tagName: '',
  tagDescription: '',
  identifierField: '',
  showSearchBar: true,
  showToolbar: false,
  showPagination: true,
  showEditForm: false
})



// 列配置相关
const columnList = ref([
  {fieldName: 'id', fieldDescription: '主键', enabled: true, searchable: false, formItem: false},
  {fieldName: 'code', fieldDescription: '编号', enabled: true, searchable: true, formItem: false},
  {fieldName: 'name', fieldDescription: '名称', enabled: true, searchable: true, formItem: false},
])

// 已选表相关
const selectedTables = ref([])

// 字段选择相关
const selectedFields = ref({})

// 关联关系相关
const relationList = ref([])

// 筛选条件相关
const filterConditions = ref([])

// 获取所有字段列表
const getAllFields = () => {
  let allFields = []
  allTables.value.forEach(table => {
    allFields = allFields.concat(table.fields)
  })
  return allFields
}

// 处理选中字段变化
const handleSelectedFieldsChange = (newSelectedFields) => {
  selectedFields.value = newSelectedFields
  updateColumnList()
}

// 根据选择的字段更新列配置
const updateColumnList = () => {
  let newColumnList = []
  selectedTables.value.forEach(table => {
    const fields = selectedFields.value[table.name] || []
    fields.forEach(field => {
      const fieldInfo = getTableFields(table.name).find(f => f.name === field)
      newColumnList.push({
        fieldName: field,
        fieldDescription: fieldInfo ? fieldInfo.chineseName : field,
        enabled: true,
        searchable: false,
        formItem: false
      })
    })
  })
  columnList.value = newColumnList
}

// 获取指定表的字段列表
const getTableFields = (tableName) => {
  const table = allTables.value.find(item => item.name === tableName)
  return table ? table.fields : []
}




// 编辑弹窗相关
const showEditDialog = ref(false)
const editActiveTab = ref('editTagConfig')
const editTagForm = ref({
  tagName: '',
  tagDescription: '',
  identifierField: '',
  showSearchBar: true,
  showToolbar: false,
  showPagination: true,
  showEditForm: false
})
const editColumnList = ref([])

// 表单设计器相关
const showFormDesignerDialog = ref(false)
const formDesign = ref({
  fields: []
})

// 打开编辑弹窗
const openEditDialog = () => {
  // 复制当前配置到编辑表单
  editTagForm.value = {...tagForm.value}
  editColumnList.value = JSON.parse(JSON.stringify(columnList.value))
  showEditDialog.value = true
}

// 保存编辑
const saveEdit = () => {
  // 更新原始配置
  tagForm.value = {...editTagForm.value}
  columnList.value = JSON.parse(JSON.stringify(editColumnList.value))
  showEditDialog.value = false
}

// 添加表单字段
const addFormField = (type) => {
  const field = {
    type: type,
    label: `新${getFieldTypeName(type)}`,
    name: `field_${Date.now()}`,
    required: false,
    options: ''
  }
  formDesign.value.fields.push(field)
}

// 删除表单字段
const removeFormField = (index) => {
  formDesign.value.fields.splice(index, 1)
}

// 获取字段类型名称
const getFieldTypeName = (type) => {
  const typeMap = {
    text: '文本框',
    select: '下拉框',
    date: '日期选择器',
    checkbox: '复选框',
    radio: '单选框'
  }
  return typeMap[type] || type
}

// 保存表单设计
const saveFormDesign = () => {
  // 保存表单设计配置
  console.log('保存表单设计:', formDesign.value)
  showFormDesignerDialog.value = false
}

// 根据列配置生成表单
const generateFormFromConfig = () => {
  // 清空现有表单设计
  formDesign.value.fields = []
  
  // 遍历列配置，生成表单字段
  columnList.value.forEach(column => {
    if (column.formItem) {
      const field = {
        type: 'text', // 默认文本框
        label: column.fieldDescription,
        name: column.fieldName,
        required: false
      }
      formDesign.value.fields.push(field)
    }
  })
  
  console.log('根据配置生成表单:', formDesign.value)
}



</script>

<style scoped>
.table-relation-config {
  padding: 20px;
  max-width: 1200px;
  margin: 0 auto;
}

/* 标签页样式 */
.el-tabs {
  margin-bottom: 30px;
}

/* 基础配置样式 */
.base-config {
  margin-bottom: 30px;
  padding: 15px;
  border: 1px solid #e6e6e6;
  border-radius: 8px;
}

/* 表单样式 */
.el-form {
  margin-bottom: 20px;
}

.el-form-item {
  margin-bottom: 15px;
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

/* 配置展开项样式 */
.config-items {
  margin-top: 20px;
}

.collapse-content {
  padding: 15px;
  background-color: #f9f9f9;
  border-radius: 4px;
}

/* 标题样式 */
h3, h4 {
  margin: 0 0 10px 0;
  color: #303133;
}

h4 {
  font-size: 14px;
  font-weight: 500;
}
</style>