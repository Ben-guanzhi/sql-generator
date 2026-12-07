<template>
  <div class="dynamic-render-config">
    <div class="config-toolbar">
      <el-button type="primary" @click="addConfigItem">添加配置项</el-button>
      <el-button @click="previewRender">预览渲染</el-button>
    </div>

    <el-tabs v-model="activeTab">
      <el-tab-pane label="配置编辑" name="configEdit">
        <div class="config-list">
          <div v-if="configItems.length === 0" class="empty-tip">
            <el-empty description="暂无配置项，点击上方按钮添加" />
          </div>
          <div v-else>
            <div
              v-for="(item, index) in configItems"
              :key="index"
              class="config-item"
            >
              <div class="config-item-header">
                <span class="item-label">{{ item.label || '未命名配置' }}</span>
                <div class="item-actions">
                  <el-button size="small" @click="moveUp(index)" :disabled="index === 0">
                    <el-icon><ArrowUp /></el-icon>
                  </el-button>
                  <el-button size="small" @click="moveDown(index)" :disabled="index === configItems.length - 1">
                    <el-icon><ArrowDown /></el-icon>
                  </el-button>
                  <el-button size="small" type="danger" @click="removeConfigItem(index)">
                    <el-icon><Delete /></el-icon>
                  </el-button>
                </div>
              </div>
              <el-form :model="item" label-width="100px" class="config-form">
                <el-form-item label="字段名称">
                  <el-input v-model="item.name" placeholder="请输入字段名称" />
                </el-form-item>
                <el-form-item label="字段标签">
                  <el-input v-model="item.label" placeholder="请输入字段标签" />
                </el-form-item>
                <el-form-item label="组件类型">
                  <el-select v-model="item.type" placeholder="请选择组件类型">
                    <el-option label="文本框" value="input" />
                    <el-option label="文本域" value="textarea" />
                    <el-option label="数字输入框" value="number" />
                    <el-option label="下拉框" value="select" />
                    <el-option label="单选框" value="radio" />
                    <el-option label="复选框" value="checkbox" />
                    <el-option label="开关" value="switch" />
                    <el-option label="日期选择器" value="date" />
                    <el-option label="时间选择器" value="time" />
                    <el-option label="日期时间选择器" value="datetime" />
                    <el-option label="评分" value="rate" />
                    <el-option label="滑块" value="slider" />
                    <el-option label="颜色选择器" value="color" />
                  </el-select>
                </el-form-item>
                <el-form-item label="占位文本">
                  <el-input v-model="item.placeholder" placeholder="请输入占位文本" />
                </el-form-item>
                <el-form-item label="是否必填">
                  <el-switch v-model="item.required" />
                </el-form-item>
                <el-form-item label="是否禁用">
                  <el-switch v-model="item.disabled" />
                </el-form-item>
                <el-form-item v-if="hasOptions(item.type)" label="选项配置">
                  <div class="options-config">
                    <div v-for="(option, optIndex) in item.options" :key="optIndex" class="option-item">
                      <el-input v-model="option.label" placeholder="显示文本" style="width: 150px; margin-right: 10px;" />
                      <el-input v-model="option.value" placeholder="值" style="width: 150px; margin-right: 10px;" />
                      <el-button size="small" type="danger" @click="removeOption(item, optIndex)">
                        <el-icon><Delete /></el-icon>
                      </el-button>
                    </div>
                    <el-button size="small" @click="addOption(item)">添加选项</el-button>
                  </div>
                </el-form-item>
                <el-form-item v-if="item.type === 'number'" label="最小值">
                  <el-input-number v-model="item.min" />
                </el-form-item>
                <el-form-item v-if="item.type === 'number'" label="最大值">
                  <el-input-number v-model="item.max" />
                </el-form-item>
                <el-form-item v-if="item.type === 'number'" label="步长">
                  <el-input-number v-model="item.step" :min="0.01" />
                </el-form-item>
                <el-form-item v-if="item.type === 'slider'" label="滑块最小值">
                  <el-input-number v-model="item.min" />
                </el-form-item>
                <el-form-item v-if="item.type === 'slider'" label="滑块最大值">
                  <el-input-number v-model="item.max" />
                </el-form-item>
                <el-form-item v-if="item.type === 'slider'" label="显示输入框">
                  <el-switch v-model="item.showInput" />
                </el-form-item>
                <el-form-item v-if="item.type === 'rate'" label="最大分值">
                  <el-input-number v-model="item.max" :min="1" :max="10" />
                </el-form-item>
                <el-form-item v-if="item.type === 'rate'" label="允许半选">
                  <el-switch v-model="item.allowHalf" />
                </el-form-item>
                <el-form-item v-if="item.type === 'textarea'" label="行数">
                  <el-input-number v-model="item.rows" :min="2" :max="20" />
                </el-form-item>
                <el-form-item label="默认值">
                  <el-input v-model="item.defaultValue" placeholder="请输入默认值" />
                </el-form-item>
              </el-form>
            </div>
          </div>
        </div>
      </el-tab-pane>

      <el-tab-pane label="预览渲染" name="preview">
        <div class="preview-area">
          <el-card>
            <template #header>
              <div class="card-header">
                <span>渲染预览</span>
              </div>
            </template>
            <el-form :model="formData" label-width="120px">
              <template v-for="(item, index) in configItems" :key="index">
                <el-form-item
                  :label="item.label"
                  :prop="item.name"
                  :required="item.required"
                >
                  <render-component
                    :config="item"
                    :model-value="formData[item.name]"
                    @update:model-value="(val) => formData[item.name] = val"
                  />
                </el-form-item>
              </template>
            </el-form>
          </el-card>
        </div>
      </el-tab-pane>

      <el-tab-pane label="JSON 配置" name="jsonConfig">
        <div class="json-area">
          <el-input
            v-model="jsonString"
            type="textarea"
            :rows="20"
            placeholder="JSON 配置"
          />
          <div class="json-actions">
            <el-button type="primary" @click="applyJsonConfig">应用配置</el-button>
            <el-button @click="formatJson">格式化</el-button>
          </div>
        </div>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { ArrowUp, ArrowDown, Delete } from '@element-plus/icons-vue'

const props = defineProps({
  modelValue: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['update:modelValue'])

const activeTab = ref('configEdit')
const configItems = ref([])
const formData = ref({})

const jsonString = computed({
  get: () => {
    return JSON.stringify(configItems.value, null, 2)
  },
  set: (val) => {
    try {
      const parsed = JSON.parse(val)
      if (Array.isArray(parsed)) {
        configItems.value = parsed
      }
    } catch (e) {
    }
  }
})

const hasOptions = (type) => {
  return ['select', 'radio', 'checkbox'].includes(type)
}

const createDefaultConfigItem = () => {
  return {
    name: `field_${Date.now()}`,
    label: '新配置项',
    type: 'input',
    placeholder: '',
    required: false,
    disabled: false,
    options: [],
    min: undefined,
    max: undefined,
    step: 1,
    showInput: false,
    allowHalf: false,
    rows: 3,
    defaultValue: ''
  }
}

const addConfigItem = () => {
  configItems.value.push(createDefaultConfigItem())
  updateFormData()
}

const removeConfigItem = (index) => {
  configItems.value.splice(index, 1)
  updateFormData()
}

const moveUp = (index) => {
  if (index > 0) {
    const temp = configItems.value[index]
    configItems.value[index] = configItems.value[index - 1]
    configItems.value[index - 1] = temp
  }
}

const moveDown = (index) => {
  if (index < configItems.value.length - 1) {
    const temp = configItems.value[index]
    configItems.value[index] = configItems.value[index + 1]
    configItems.value[index + 1] = temp
  }
}

const addOption = (item) => {
  if (!item.options) {
    item.options = []
  }
  item.options.push({
    label: `选项${item.options.length + 1}`,
    value: `option_${item.options.length + 1}`
  })
}

const removeOption = (item, index) => {
  item.options.splice(index, 1)
}

const updateFormData = () => {
  configItems.value.forEach(item => {
    if (formData.value[item.name] === undefined) {
      formData.value[item.name] = item.defaultValue
    }
  })
}

const previewRender = () => {
  activeTab.value = 'preview'
}

const applyJsonConfig = () => {
  try {
    const parsed = JSON.parse(jsonString.value)
    if (Array.isArray(parsed)) {
      configItems.value = parsed
      updateFormData()
    }
  } catch (e) {
    alert('JSON 格式错误')
  }
}

const formatJson = () => {
  try {
    const parsed = JSON.parse(jsonString.value)
    jsonString.value = JSON.stringify(parsed, null, 2)
  } catch (e) {
    alert('JSON 格式错误')
  }
}

watch(configItems, (newVal) => {
  emit('update:modelValue', newVal)
  updateFormData()
}, { deep: true })

if (props.modelValue && props.modelValue.length > 0) {
  configItems.value = props.modelValue
} else {
  configItems.value = [
    {
      name: 'username',
      label: '用户名',
      type: 'input',
      placeholder: '请输入用户名',
      required: true,
      disabled: false,
      options: [],
      defaultValue: ''
    },
    {
      name: 'gender',
      label: '性别',
      type: 'radio',
      placeholder: '',
      required: true,
      disabled: false,
      options: [
        { label: '男', value: 'male' },
        { label: '女', value: 'female' }
      ],
      defaultValue: 'male'
    }
  ]
}

updateFormData()
</script>

<script>
const RenderComponent = {
  name: 'RenderComponent',
  props: {
    config: {
      type: Object,
      required: true
    },
    modelValue: [String, Number, Boolean, Array, Date]
  },
  emits: ['update:modelValue'],
  template: `
    <component
      :is="getComponentName()"
      v-bind="getComponentProps()"
      :model-value="modelValue"
      @update:model-value="(val) => $emit('update:modelValue', val)"
    >
      <template v-if="hasOptions(config.type)" #default>
        <component
          v-for="(option, index) in config.options"
          :key="index"
          :is="getOptionComponentName()"
          :label="option.value"
        >
          {{ option.label }}
        </component>
      </template>
    </component>
  `,
  methods: {
    getComponentName() {
      const typeMap = {
        input: 'el-input',
        textarea: 'el-input',
        number: 'el-input-number',
        select: 'el-select',
        radio: 'el-radio-group',
        checkbox: 'el-checkbox-group',
        switch: 'el-switch',
        date: 'el-date-picker',
        time: 'el-time-picker',
        datetime: 'el-date-picker',
        rate: 'el-rate',
        slider: 'el-slider',
        color: 'el-color-picker'
      }
      return typeMap[this.config.type] || 'el-input'
    },
    getOptionComponentName() {
      const typeMap = {
        select: 'el-option',
        radio: 'el-radio',
        checkbox: 'el-checkbox'
      }
      return typeMap[this.config.type]
    },
    getComponentProps() {
      const props = {
        placeholder: this.config.placeholder,
        disabled: this.config.disabled
      }
      
      switch (this.config.type) {
        case 'textarea':
          props.type = 'textarea'
          props.rows = this.config.rows || 3
          break
        case 'number':
          if (this.config.min !== undefined) props.min = this.config.min
          if (this.config.max !== undefined) props.max = this.config.max
          if (this.config.step !== undefined) props.step = this.config.step
          break
        case 'datetime':
          props.type = 'datetime'
          break
        case 'rate':
          if (this.config.max !== undefined) props.max = this.config.max
          if (this.config.allowHalf !== undefined) props.allowHalf = this.config.allowHalf
          break
        case 'slider':
          if (this.config.min !== undefined) props.min = this.config.min
          if (this.config.max !== undefined) props.max = this.config.max
          if (this.config.showInput !== undefined) props.showInput = this.config.showInput
          break
      }
      
      return props
    },
    hasOptions(type) {
      return ['select', 'radio', 'checkbox'].includes(type)
    }
  }
}

export default {
  components: {
    RenderComponent
  }
}
</script>

<style scoped>
.dynamic-render-config {
  padding: 20px;
}

.config-toolbar {
  margin-bottom: 20px;
  padding: 10px;
  background-color: #f5f7fa;
  border-radius: 4px;
}

.config-toolbar .el-button {
  margin-right: 10px;
}

.config-list {
  margin-top: 20px;
}

.empty-tip {
  padding: 40px;
}

.config-item {
  margin-bottom: 20px;
  padding: 15px;
  border: 1px solid #e6e6e6;
  border-radius: 8px;
  background-color: #fff;
}

.config-item-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
  padding-bottom: 10px;
  border-bottom: 1px solid #e6e6e6;
}

.item-label {
  font-weight: 600;
  font-size: 14px;
  color: #303133;
}

.item-actions .el-button {
  margin-left: 5px;
}

.config-form {
  margin-top: 10px;
}

.options-config {
  width: 100%;
}

.option-item {
  display: flex;
  align-items: center;
  margin-bottom: 10px;
}

.preview-area {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.json-area {
  padding: 20px;
}

.json-actions {
  margin-top: 15px;
}

.json-actions .el-button {
  margin-right: 10px;
}
</style>
