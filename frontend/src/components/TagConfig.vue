<template>
  <div class="tag-config">
    <div class="base-config">
      <h3>基础配置</h3>
      <el-form :model="tagForm" label-width="120px" inline>
        <el-form-item label="标签名称" required>
          <el-input v-model="tagForm.tagName" placeholder="请输入标签名称" style="width: 200px"/>
        </el-form-item>
        <el-form-item label="标签描述" required>
          <el-input v-model="tagForm.tagDescription" placeholder="请输入标签描述" style="width: 300px"/>
        </el-form-item>
        <el-form-item label="标识字段" required>
          <el-select v-model="tagForm.identifierField" placeholder="请选择标识字段" style="width: 200px">
            <el-option
                v-for="field in getAllFields()"
                :key="field.name"
                :label="field.chineseName + ' (' + field.name + ')'"
                :value="field.name"
            />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-checkbox v-model="tagForm.showSearchBar">显示搜索栏</el-checkbox>
          <el-checkbox v-model="tagForm.showToolbar" style="margin-left: 20px">显示工具栏</el-checkbox>
          <el-checkbox v-model="tagForm.showPagination" style="margin-left: 20px">显示分页栏</el-checkbox>
          <el-checkbox v-model="tagForm.showEditForm" style="margin-left: 20px">显示编辑表单</el-checkbox>
        </el-form-item>
      </el-form>

      <!-- 配置展开项 -->
      <div class="config-items">
        <el-collapse>
          <el-collapse-item title="搜索栏配置">
            <div class="collapse-content">
              <el-form :model="searchBarConfig" label-width="150px">
                <el-form-item label="按钮栏宽度占比">
                  <el-select v-model="searchBarConfig.buttonWidthRatio" placeholder="请选择">
                    <el-option label="1/4" value="1/4"/>
                    <el-option label="1/3" value="1/3"/>
                    <el-option label="1/2" value="1/2"/>
                    <el-option label="2/3" value="2/3"/>
                    <el-option label="3/4" value="3/4"/>
                    <el-option label="1" value="1"/>
                  </el-select>
                </el-form-item>
                <el-form-item label="按钮栏对齐方式">
                  <el-select v-model="searchBarConfig.buttonAlign" placeholder="请选择">
                    <el-option label="居中" value="center"/>
                    <el-option label="左对齐" value="left"/>
                    <el-option label="右对齐" value="right"/>
                  </el-select>
                </el-form-item>
              </el-form>
            </div>
          </el-collapse-item>
          <el-collapse-item title="工具栏配置">
            <div class="collapse-content">
              <el-form :model="toolbarConfig" label-width="150px">
                <el-form-item>
                  <el-checkbox v-model="toolbarConfig.showAddButton">新增按钮</el-checkbox>
                  <el-checkbox v-model="toolbarConfig.showDeleteButton" style="margin-left: 20px">删除按钮</el-checkbox>
                  <el-checkbox v-model="toolbarConfig.showRefreshButton" style="margin-left: 20px">刷新按钮</el-checkbox>
                </el-form-item>
              </el-form>
            </div>
          </el-collapse-item>
          <el-collapse-item title="表格栏配置">
            <div class="collapse-content">
              <el-form :model="tableConfig" label-width="150px">
                <el-form-item>
                  <el-checkbox v-model="tableConfig.showSerialNumber">显示序号列</el-checkbox>
                  <el-checkbox v-model="tableConfig.showMultiSelect" style="margin-left: 20px">多选框</el-checkbox>
                  <el-checkbox v-model="tableConfig.showSingleSelect" style="margin-left: 20px">单选框</el-checkbox>
                  <el-checkbox v-model="tableConfig.showOperationColumn" style="margin-left: 20px">显示操作列</el-checkbox>
                  <el-checkbox v-model="tableConfig.showTableFooter" style="margin-left: 20px">显示表尾</el-checkbox>
                </el-form-item>
                <el-form-item label="操作列宽度">
                  <el-input-number v-model="tableConfig.operationColumnWidth" :min="100" :max="500" :step="10"/>
                </el-form-item>
                <el-form-item label="操作列冻结方式">
                  <el-select v-model="tableConfig.operationColumnFreeze" placeholder="请选择">
                    <el-option label="居右" value="right"/>
                    <el-option label="居左" value="left"/>
                    <el-option label="不冻结" value="none"/>
                  </el-select>
                </el-form-item>
                <el-form-item label="内容对齐方式">
                  <el-select v-model="tableConfig.contentAlign" placeholder="请选择">
                    <el-option label="居中" value="center"/>
                    <el-option label="左对齐" value="left"/>
                    <el-option label="右对齐" value="right"/>
                  </el-select>
                </el-form-item>
                <el-form-item label="头部对齐方式">
                  <el-select v-model="tableConfig.headerAlign" placeholder="请选择">
                    <el-option label="居中" value="center"/>
                    <el-option label="左对齐" value="left"/>
                    <el-option label="右对齐" value="right"/>
                  </el-select>
                </el-form-item>
              </el-form>
            </div>
          </el-collapse-item>
          <el-collapse-item title="分页栏配置">
            <div class="collapse-content">
              <el-form :model="paginationConfig" label-width="150px">
                <el-form-item label="每页个数" required>
                  <el-input-number v-model="paginationConfig.pageSize" :min="10" :max="1000" :step="10"/>
                </el-form-item>
                <el-form-item label="显示个数预设值">
                  <el-input v-model="paginationConfig.pageSizeOptions" placeholder="请输入，用逗号分隔"/>
                </el-form-item>
                <el-form-item label="对齐方式">
                  <el-select v-model="paginationConfig.align" placeholder="请选择">
                    <el-option label="居中" value="center"/>
                    <el-option label="左对齐" value="left"/>
                    <el-option label="右对齐" value="right"/>
                  </el-select>
                </el-form-item>
              </el-form>
            </div>
          </el-collapse-item>
          <el-collapse-item title="表单配置">
            <div class="collapse-content">
              <el-form :model="formConfig" label-width="150px">
                <el-form-item label="宽度">
                  <el-input v-model="formConfig.width" placeholder="请输入宽度"/>
                </el-form-item>
                <el-form-item label="高度">
                  <el-input v-model="formConfig.height" placeholder="请输入高度"/>
                </el-form-item>
                <el-form-item label="名称宽度">
                  <el-input v-model="formConfig.labelWidth" placeholder="请输入名称宽度"/>
                </el-form-item>
              </el-form>
            </div>
          </el-collapse-item>
        </el-collapse>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'
import { Setting } from '@element-plus/icons-vue'

const props = defineProps({
  tagForm: {
    type: Object,
    required: true
  },
  allFields: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['update:tagForm'])

// 搜索栏配置
const searchBarConfig = ref({
  buttonWidthRatio: '1/4',
  buttonAlign: 'center'
})

// 工具栏配置
const toolbarConfig = ref({
  showAddButton: true,
  showDeleteButton: true,
  showRefreshButton: true
})

// 表格栏配置
const tableConfig = ref({
  showSerialNumber: false,
  showMultiSelect: false,
  showSingleSelect: false,
  showOperationColumn: true,
  showTableFooter: false,
  operationColumnWidth: 200,
  operationColumnFreeze: 'right',
  contentAlign: 'center',
  headerAlign: 'center'
})

// 分页栏配置
const paginationConfig = ref({
  pageSize: 50,
  pageSizeOptions: '50,100,200,500,1000,2000',
  align: 'center'
})

// 表单配置
const formConfig = ref({
  width: '800',
  height: '90%',
  labelWidth: '140'
})

// 从父组件获取所有字段
const getAllFields = () => {
  return props.allFields
}

// 监听配置变化，同步到 tagForm
watch([searchBarConfig, toolbarConfig, tableConfig, paginationConfig, formConfig], () => {
  emit('update:tagForm', {
    ...props.tagForm,
    searchBarConfig: searchBarConfig.value,
    toolbarConfig: toolbarConfig.value,
    tableConfig: tableConfig.value,
    paginationConfig: paginationConfig.value,
    formConfig: formConfig.value
  })
}, { deep: true })

// 初始化配置
if (props.tagForm) {
  if (props.tagForm.searchBarConfig) {
    searchBarConfig.value = props.tagForm.searchBarConfig
  }
  if (props.tagForm.toolbarConfig) {
    toolbarConfig.value = props.tagForm.toolbarConfig
  }
  if (props.tagForm.tableConfig) {
    tableConfig.value = props.tagForm.tableConfig
  }
  if (props.tagForm.paginationConfig) {
    paginationConfig.value = props.tagForm.paginationConfig
  }
  if (props.tagForm.formConfig) {
    formConfig.value = props.tagForm.formConfig
  }
}
</script>

<style scoped>
.base-config {
  margin-bottom: 30px;
  padding: 15px;
  border: 1px solid #e6e6e6;
  border-radius: 8px;
}

.el-form {
  margin-bottom: 20px;
}

.el-form-item {
  margin-bottom: 15px;
}

.config-items {
  margin-top: 20px;
}

.collapse-content {
  padding: 15px;
  background-color: #f9f9f9;
  border-radius: 4px;
}

h3, h4 {
  margin: 0 0 10px 0;
  color: #303133;
}

h4 {
  font-size: 14px;
  font-weight: 500;
}
</style>