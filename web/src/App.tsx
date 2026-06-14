import { useEffect, useRef, useState } from 'react'
import {
  Alert as AntAlert,
  App as AntdApp,
  Button,
  Card,
  Col,
  Drawer,
  Empty,
  Form,
  Input,
  InputNumber,
  Layout,
  Menu,
  Row,
  Select,
  Space,
  Statistic,
  Switch,
  Table,
  Tabs,
  Tag,
  Typography,
} from 'antd'
import type { MenuProps, TableColumnsType } from 'antd'
import {
  AlertOutlined,
  DashboardOutlined,
  DeleteOutlined,
  EditOutlined,
  LockOutlined,
  LogoutOutlined,
  PlusOutlined,
  PoweroffOutlined,
  ReloadOutlined,
  ThunderboltOutlined,
  UserOutlined,
} from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import ReactECharts from 'echarts-for-react'
import { api, setCSRFToken, setUnauthorizedHandler } from './api'
import type { Alert, AlertEvent, AuthUser, InstanceProbePoint, InstanceSummary, ServiceSummary, Target } from './types'

const { Header, Content, Sider } = Layout
const { Text, Title } = Typography

type PageKey = 'overview' | 'services' | 'alerts'

const menuItems: MenuProps['items'] = [
  { key: 'overview', icon: <DashboardOutlined />, label: '总览' },
  { key: 'services', icon: <ThunderboltOutlined />, label: '服务实例' },
  { key: 'alerts', icon: <AlertOutlined />, label: '告警中心' },
]

function App() {
  const [page, setPage] = useState<PageKey>('overview')
  const [user, setUser] = useState<AuthUser | null>(null)
  const [checkingAuth, setCheckingAuth] = useState(true)
  const queryClient = useQueryClient()
  const { message, modal, notification } = AntdApp.useApp()
  const refreshTimer = useRef<number | undefined>(undefined)
  const lastAggregateNotice = useRef(0)

  const systemStatus = useQuery({
    queryKey: ['system-status'],
    queryFn: api.systemStatus,
    enabled: !!user,
    refetchInterval: 60000,
    staleTime: 15000,
    retry: false,
  })
  const refreshRuntimeViews = () => {
    queryClient.invalidateQueries({ queryKey: ['system-status'] })
    queryClient.invalidateQueries({ queryKey: ['dashboard-overview'] })
    queryClient.invalidateQueries({ queryKey: ['dashboard-services'] })
    queryClient.invalidateQueries({ queryKey: ['runtime-targets'] })
    queryClient.invalidateQueries({ queryKey: ['runtime-jobs'] })
    queryClient.invalidateQueries({ queryKey: ['metrics'] })
  }
  const systemMutation = useMutation({
    mutationFn: (running: boolean) => (running ? api.systemStart() : api.systemStop()),
    onSuccess: (status) => {
      queryClient.setQueryData(['system-status'], status)
      refreshRuntimeViews()
      message.success(status.running ? '系统已启动' : '系统已关闭')
    },
    onError: (error) => {
      message.error((error as Error).message)
    },
  })

  useEffect(() => {
    const handleUnauthorized = () => {
      setUser(null)
      queryClient.clear()
    }
    setUnauthorizedHandler(handleUnauthorized)
    api
      .me()
      .then((nextUser) => {
        setCSRFToken(nextUser.csrf_token)
        setUser(nextUser)
      })
      .catch(() => setUser(null))
      .finally(() => setCheckingAuth(false))
    return () => setUnauthorizedHandler(undefined)
  }, [queryClient])

  useEffect(() => {
    if (!user) {
      return
    }
    const source = new EventSource('/api/events')
    const refreshAlerts = () => {
      if (refreshTimer.current !== undefined) {
        return
      }
      refreshTimer.current = window.setTimeout(() => {
        refreshTimer.current = undefined
        queryClient.invalidateQueries({ queryKey: ['alerts'] })
        queryClient.invalidateQueries({ queryKey: ['alert-events'] })
      }, 30000)
    }
    const refreshTargets = () => {
      queryClient.invalidateQueries({ queryKey: ['dashboard-overview'] })
      queryClient.invalidateQueries({ queryKey: ['dashboard-services'] })
    }
    const refreshSystem = () => {
      refreshTargets()
      queryClient.invalidateQueries({ queryKey: ['system-status'] })
      queryClient.invalidateQueries({ queryKey: ['metrics'] })
    }
    source.addEventListener('alert.aggregate', (event) => {
      const now = Date.now()
      if (now - lastAggregateNotice.current > 10000) {
        lastAggregateNotice.current = now
        const data = parseEvent<AlertEvent>(event)
        notification.error({
          title: `${data.level}: ${data.scope}`,
          description: data.message,
          placement: 'bottomRight',
        })
      }
      refreshAlerts()
    })
    source.addEventListener('target.changed', refreshTargets)
    source.addEventListener('system.changed', refreshSystem)
    source.onerror = () => source.close()
    return () => {
      source.close()
      if (refreshTimer.current !== undefined) {
        window.clearTimeout(refreshTimer.current)
      }
    }
  }, [notification, queryClient, user])

  const toggleSystem = () => {
    const running = systemStatus.data?.running ?? true
    if (running) {
      modal.confirm({
        title: '关闭系统监控',
        content: '关闭后将停止所有实例监控和告警写入，历史数据仍可查询。',
        okText: '关闭系统',
        okButtonProps: { danger: true },
        onOk: () => systemMutation.mutate(false),
      })
      return
    }
    systemMutation.mutate(true)
  }

  const logout = async () => {
    try {
      await api.logout()
    } finally {
      setCSRFToken()
      setUser(null)
      queryClient.clear()
    }
  }

  if (checkingAuth) {
    return (
      <div className="auth-shell">
        <Card className="auth-card">
          <Space orientation="vertical" size={12} className="full">
            <Title level={3}>GoWatch</Title>
            <Text type="secondary">正在确认登录状态...</Text>
          </Space>
        </Card>
      </div>
    )
  }

  if (!user) {
    return <LoginScreen onLogin={setUser} />
  }

  return (
    <Layout className="shell">
      <Sider width={224} theme="light" className="sidebar">
        <div className="brand">
          <div className="brand-mark">GW</div>
          <div>
            <Text strong>GoWatch</Text>
            <div className="muted">Monitoring Console</div>
          </div>
        </div>
        <Menu mode="inline" selectedKeys={[page]} items={menuItems} onClick={({ key }) => setPage(key as PageKey)} />
      </Sider>
      <Layout>
        <Header className="topbar">
          <Title level={4} className="page-title">
            {page === 'overview' ? '监控总览' : page === 'services' ? '服务与实例' : '告警中心'}
          </Title>
          <Space>
            <Tag color={(systemStatus.data?.running ?? true) ? 'success' : 'default'} className="system-status-tag">
              {(systemStatus.data?.running ?? true) ? '系统运行中' : '系统已关闭'}
            </Tag>
            <Button
              danger={systemStatus.data?.running ?? true}
              icon={<PoweroffOutlined />}
              loading={systemMutation.isPending}
              disabled={systemStatus.isLoading}
              onClick={toggleSystem}
            >
              {(systemStatus.data?.running ?? true) ? '关闭系统' : '启动系统'}
            </Button>
            <Text type="secondary">{user.username}</Text>
            <Button icon={<ReloadOutlined />} onClick={() => queryClient.invalidateQueries()}>
              刷新
            </Button>
            <Button icon={<LogoutOutlined />} onClick={logout}>
              登出
            </Button>
          </Space>
        </Header>
        <Content className="content">
          {page === 'overview' && <Overview />}
          {page === 'services' && <Services />}
          {page === 'alerts' && <Alerts />}
        </Content>
      </Layout>
    </Layout>
  )
}

function LoginScreen(props: { onLogin: (user: AuthUser) => void }) {
  const { message } = AntdApp.useApp()
  const [form] = Form.useForm<{ username: string; password: string }>()
  const loginMutation = useMutation({
    mutationFn: (values: { username: string; password: string }) => api.login(values.username, values.password),
    onSuccess: (user) => {
      props.onLogin(user)
      message.success('登录成功')
    },
    onError: (error) => {
      message.error((error as Error).message)
    },
  })

  return (
    <div className="auth-shell">
      <Card className="auth-card">
        <Space orientation="vertical" size={20} className="full">
          <div>
            <Title level={3} className="auth-title">
              GoWatch
            </Title>
            <Text type="secondary">Monitoring Console</Text>
          </div>
          <Form form={form} layout="vertical" onFinish={(values) => loginMutation.mutate(values)}>
            <Form.Item name="username" label="账号" rules={[{ required: true, message: '请输入账号' }]}>
              <Input prefix={<UserOutlined />} autoComplete="username" />
            </Form.Item>
            <Form.Item name="password" label="密码" rules={[{ required: true, message: '请输入密码' }]}>
              <Input.Password prefix={<LockOutlined />} autoComplete="current-password" />
            </Form.Item>
            <Button type="primary" htmlType="submit" block loading={loginMutation.isPending}>
              登录
            </Button>
          </Form>
        </Space>
      </Card>
    </div>
  )
}

function Overview() {
  const overview = useQuery({
    queryKey: ['dashboard-overview'],
    queryFn: () => api.dashboardOverview('1m'),
    refetchInterval: 60000,
    staleTime: 30000,
    retry: false,
  })
  const stats = overview.data?.stats

  return (
    <Space orientation="vertical" size={16} className="full overview-page">
      <Row gutter={[16, 16]}>
        <StatCard title="服务" value={stats?.service_count ?? 0} />
        <StatCard title="实例" value={stats?.enabled_targets ?? 0} suffix={`/ ${stats?.total_targets ?? 0}`} />
        <StatCard title="运行中" value={stats?.active_targets ?? 0} />
        <StatCard title="成功率" value={stats?.success_rate ?? 0} precision={1} suffix="%" />
        <StatCard title="P95 / P99" value={`${stats?.p95_latency_ms ?? 0} / ${stats?.p99_latency_ms ?? 0}ms`} />
        <StatCard title="告警 / 事故" value={`${stats?.active_alert_count ?? 0} / ${stats?.active_incident_count ?? 0}`} />
      </Row>
      <Row gutter={[16, 16]} className="overview-primary-row">
        <Col xs={24} xl={16}>
          <Card title="整体趋势" loading={overview.isLoading} className="overview-card">
            <ReactECharts option={dashboardTrendOption(overview.data?.trend)} className="trend-chart" />
          </Card>
        </Col>
        <Col xs={24} xl={8}>
          <Card title="当前状态" loading={overview.isLoading} className="overview-card">
            <Space orientation="vertical" size={16} className="full">
              <div className="health-score">
                <div>
                  <Text type="secondary">1 分钟窗口</Text>
                  <Title level={2}>{healthLabel(stats?.active_incident_count ?? 0, stats?.failure_rate ?? 0)}</Title>
                </div>
                {statusTag((stats?.active_incident_count ?? 0) > 0 ? 'incident' : (stats?.failure_rate ?? 0) > 0 ? 'warning' : 'healthy')}
              </div>
              <Row gutter={[12, 12]}>
                <Col span={12}>
                  <Statistic title="失败率" value={stats?.failure_rate ?? 0} precision={1} suffix="%" />
                </Col>
                <Col span={12}>
                  <Statistic title="平均延迟" value={stats?.average_latency_ms ?? 0} precision={1} suffix="ms" />
                </Col>
                <Col span={12}>
                  <Statistic title="探测结果" value={stats?.total_results ?? 0} />
                </Col>
                <Col span={12}>
                  <Statistic title="结果队列" value={`${overview.data?.result_queue_len ?? 0}/${overview.data?.result_queue_capacity ?? 0}`} />
                </Col>
              </Row>
            </Space>
          </Card>
        </Col>
      </Row>
      <Row gutter={[16, 16]} className="overview-secondary-row">
        <Col xs={24} xl={14}>
          <Card title="需要关注的服务" loading={overview.isLoading} className="overview-card">
            <Table<ServiceSummary>
              size="small"
              rowKey="job"
              pagination={false}
              dataSource={overview.data?.top_services ?? []}
              columns={[
                { title: '状态', dataIndex: 'status', render: statusTag, width: 90 },
                { title: '服务', dataIndex: 'job', ellipsis: true },
                { title: '实例', render: (_, row) => `${row.active_targets}/${row.enabled_targets}/${row.total_targets}`, width: 110 },
                { title: '成功率', render: (_, row) => `${row.success_rate.toFixed(1)}%` },
                { title: 'P95', dataIndex: 'p95_latency_ms', render: (v) => `${v}ms` },
                { title: '告警', dataIndex: 'alert_count' },
              ]}
            />
          </Card>
        </Col>
        <Col xs={24} xl={10}>
          <Card title="最近聚合告警" loading={overview.isLoading} className="overview-card">
            <Table<AlertEvent>
              size="small"
              rowKey="event_key"
              pagination={false}
              scroll={{ y: 260 }}
              dataSource={overview.data?.recent_alert_events ?? []}
              columns={[
                { title: '级别', dataIndex: 'level', render: levelTag, width: 86 },
                { title: '范围', dataIndex: 'scope', width: 120, ellipsis: true },
                { title: '影响', dataIndex: 'affected_count', width: 70 },
                { title: '消息', dataIndex: 'message', ellipsis: true },
                { title: '最后出现', dataIndex: 'last_seen_at', width: 170, render: formatTime },
              ]}
            />
          </Card>
        </Col>
      </Row>
      {overview.error && <AntAlert type="error" title={(overview.error as Error).message} />}
    </Space>
  )
}

function Services() {
  const { modal, message } = AntdApp.useApp()
  const queryClient = useQueryClient()
  const [drawerOpen, setDrawerOpen] = useState(false)
  const [editing, setEditing] = useState<Target | null>(null)
  const [selectedJob, setSelectedJob] = useState<string>()
  const [selectedTarget, setSelectedTarget] = useState<number>()
  const [form] = Form.useForm<Partial<Target>>()

  const dashboard = useQuery({
    queryKey: ['dashboard-services', selectedJob, selectedTarget],
    queryFn: () => api.dashboardServices({ job: selectedJob, target_id: selectedTarget, window: '1m' }),
    refetchInterval: 60000,
    staleTime: 30000,
  })
  const services = dashboard.data?.services ?? []
  const effectiveJob = selectedJob || dashboard.data?.selected_job
  const selectedInstance = dashboard.data?.selected_instance
  const instancePoints = dashboard.data?.instance_points ?? []

  const invalidate = () => {
    queryClient.invalidateQueries({ queryKey: ['dashboard-services'] })
    queryClient.invalidateQueries({ queryKey: ['dashboard-overview'] })
  }
  const saveMutation = useMutation({
    mutationFn: (target: Partial<Target>) => (editing ? api.updateTarget(editing.id, target) : api.createTarget(target)),
    onSuccess: () => {
      message.success('实例已保存')
      setDrawerOpen(false)
      setEditing(null)
      invalidate()
    },
  })
  const enabledMutation = useMutation({
    mutationFn: ({ id, enabled }: { id: number; enabled: boolean }) => api.setTargetEnabled(id, enabled),
    onSuccess: invalidate,
  })
  const deleteMutation = useMutation({
    mutationFn: api.deleteTarget,
    onSuccess: () => {
      message.success('实例已删除')
      invalidate()
    },
  })
  const jobEnabledMutation = useMutation({
    mutationFn: ({ job, enabled }: { job: string; enabled: boolean }) => api.setJobEnabled(job, enabled),
    onSuccess: invalidate,
  })
  const deleteJobMutation = useMutation({
    mutationFn: api.deleteJob,
    onSuccess: () => {
      message.success('服务已删除')
      invalidate()
    },
  })

  const openCreate = () => {
    setEditing(null)
    form.setFieldsValue({ job: effectiveJob, method: 'GET', timeout_ms: 2000, interval_sec: 10, enabled: true })
    setDrawerOpen(true)
  }
  const openEdit = (target: InstanceSummary) => {
    const editable = {
      id: target.target_id,
      job: target.target_job,
      name: target.target_name,
      url: target.url,
      method: target.method as Target['method'],
      timeout_ms: target.timeout_ms,
      interval_sec: target.interval_sec,
      enabled: target.enabled,
    }
    setEditing(editable)
    form.setFieldsValue(editable)
    setDrawerOpen(true)
  }

  return (
    <Space orientation="vertical" size={16} className="full services-page">
      <Row gutter={[16, 16]} className="services-layout">
        <Col xs={24} lg={6} xl={5}>
          <Card
            title="服务"
            loading={dashboard.isLoading}
            extra={
              <Button size="small" type="primary" icon={<PlusOutlined />} onClick={openCreate}>
                添加
              </Button>
            }
            className="service-nav-card"
          >
            <div className="service-list">
              {services.map((service) => (
                <button
                  key={service.job}
                  className={`service-item ${service.job === effectiveJob ? 'active' : ''}`}
                  onClick={() => {
                    setSelectedJob(service.job)
                    setSelectedTarget(undefined)
                  }}
                >
                  <span>
                    <strong>{service.job}</strong>
                    <Text type="secondary">{service.active_targets}/{service.enabled_targets}/{service.total_targets} 实例</Text>
                  </span>
                  {statusTag(service.status)}
                </button>
              ))}
            </div>
          </Card>
        </Col>
        <Col xs={24} lg={18} xl={19}>
          <Space orientation="vertical" size={16} className="full">
            <Card>
              <Space wrap>
                <Select
                  className="service-select"
                  placeholder="展示服务"
                  value={effectiveJob}
                  onChange={(job) => {
                    setSelectedJob(job)
                    setSelectedTarget(undefined)
                  }}
                  options={services.map((service) => ({ value: service.job, label: service.job }))}
                />
                <Button disabled={!effectiveJob} onClick={() => effectiveJob && jobEnabledMutation.mutate({ job: effectiveJob, enabled: true })}>
                  启动服务
                </Button>
                <Button disabled={!effectiveJob} onClick={() => effectiveJob && jobEnabledMutation.mutate({ job: effectiveJob, enabled: false })}>
                  关闭服务
                </Button>
                <Button
                  danger
                  disabled={!effectiveJob}
                  icon={<DeleteOutlined />}
                  onClick={() =>
                    effectiveJob &&
                    modal.confirm({
                      title: `删除服务 ${effectiveJob}`,
                      content: '将删除该服务下所有实例。',
                      onOk: () => deleteJobMutation.mutate(effectiveJob),
                    })
                  }
                >
                  删除服务
                </Button>
              </Space>
            </Card>
            <Row gutter={[16, 16]}>
              <Col xs={24} xl={15}>
                <Card
                  title={effectiveJob ? `实例列表 - ${effectiveJob}` : '实例列表'}
                  loading={dashboard.isLoading}
                  extra={<Text type="secondary">当前服务 {dashboard.data?.instances.length ?? 0} 个实例</Text>}
                >
                  <Table<InstanceSummary>
                    size="small"
                    rowKey="target_id"
                    dataSource={dashboard.data?.instances ?? []}
                    pagination={{ pageSize: 50, showSizeChanger: true, pageSizeOptions: [20, 50, 100, 200] }}
                    scroll={{ y: 560, x: 1100 }}
                    rowClassName={(row) => (row.target_id === selectedTarget ? 'selected-row' : '')}
                    onRow={(row) => ({ onClick: () => setSelectedTarget(row.target_id) })}
                    columns={serviceColumns(openEdit, enabledMutation.mutate, (id) =>
                      modal.confirm({ title: '删除实例', content: '确认删除该监控实例？', onOk: () => deleteMutation.mutate(id) }),
                    )}
                    expandable={{
                      expandedRowRender: (row) => (
                        <div className="expanded">
                          <div>URL: {row.url}</div>
                          <div>最近错误: {row.last_error || '-'}</div>
                        </div>
                      ),
                    }}
                  />
                </Card>
              </Col>
              <Col xs={24} xl={9}>
                <Card title="实例详情" className="instance-detail-card">
                  {selectedInstance ? (
                    <Space orientation="vertical" size={16} className="full">
                      <div className="instance-title">
                        <div>
                          <Title level={5}>{selectedInstance.target_name}</Title>
                          <Text type="secondary">{selectedInstance.url}</Text>
                        </div>
                        {statusTag(selectedInstance.status)}
                      </div>
                      <Row gutter={[12, 12]}>
                        <Col span={12}>
                          <Statistic title="最近延迟" value={selectedInstance.last_latency_ms} suffix="ms" />
                        </Col>
                        <Col span={12}>
                          <Statistic title="状态码" value={selectedInstance.last_status || '-'} />
                        </Col>
                        <Col span={12}>
                          <Statistic title="1分钟成功率" value={selectedInstance.window_success_rate} precision={1} suffix="%" />
                        </Col>
                        <Col span={12}>
                          <Statistic title="1分钟成功/失败" value={`${selectedInstance.window_success_count}/${selectedInstance.window_failure_count}`} />
                        </Col>
                        <Col span={12}>
                          <Statistic title="连续失败" value={selectedInstance.consecutive_failures} />
                        </Col>
                        <Col span={12}>
                          <Statistic title="探测周期" value={selectedInstance.interval_sec} suffix="s" />
                        </Col>
                      </Row>
                      <ReactECharts option={instancePointsOption(instancePoints)} className="instance-chart" />
                      <Space>
                        <Text type="secondary">最近探测：{formatTime(selectedInstance.last_probe_at)}</Text>
                        {lastProbeTag(selectedInstance)}
                      </Space>
                    </Space>
                  ) : (
                    <Empty description="选择一个实例查看最近一分钟真实探测数据" />
                  )}
                </Card>
              </Col>
            </Row>
          </Space>
        </Col>
      </Row>
      <Drawer
        title={editing ? '编辑实例' : '添加实例'}
        size={480}
        open={drawerOpen}
        onClose={() => setDrawerOpen(false)}
        extra={
          <Button type="primary" onClick={() => form.submit()} loading={saveMutation.isPending}>
            保存
          </Button>
        }
      >
        <Form form={form} layout="vertical" onFinish={(values) => saveMutation.mutate(values)}>
          <Form.Item name="job" label="服务" rules={[{ required: true }]}>
            <Input placeholder="payment" />
          </Form.Item>
          <Form.Item name="name" label="实例名称" rules={[{ required: true }]}>
            <Input placeholder="payment-1" />
          </Form.Item>
          <Form.Item name="url" label="探测 URL" rules={[{ required: true, type: 'url' }]}>
            <Input placeholder="http://localhost:9000/ok" />
          </Form.Item>
          <Row gutter={12}>
            <Col span={8}>
              <Form.Item name="method" label="方法">
                <Select options={[{ value: 'GET' }, { value: 'HEAD' }]} />
              </Form.Item>
            </Col>
            <Col span={8}>
              <Form.Item name="timeout_ms" label="超时 ms">
                <InputNumber min={1} className="full" />
              </Form.Item>
            </Col>
            <Col span={8}>
              <Form.Item name="interval_sec" label="间隔 s">
                <InputNumber min={1} className="full" />
              </Form.Item>
            </Col>
          </Row>
          <Form.Item name="enabled" label="启用" valuePropName="checked">
            <Switch />
          </Form.Item>
        </Form>
      </Drawer>
    </Space>
  )
}

function Alerts() {
  const [level, setLevel] = useState<string>()
  const [rule, setRule] = useState<string>()
  const [scope, setScope] = useState<string>()
  const alertEvents = useQuery({
    queryKey: ['alert-events', level, rule, scope],
    queryFn: () => api.alertEvents({ since: '15m', level, rule, scope, limit: 200 }),
    refetchInterval: 60000,
  })
  const alerts = useQuery({
    queryKey: ['alerts', level, rule, scope],
    queryFn: () => api.alerts({ since: '15m', level, rule, job: scope, limit: 200 }),
    refetchInterval: 60000,
  })
  const filters = (
    <Space wrap>
      <Select allowClear placeholder="级别" value={level} onChange={setLevel} className="filter-select" options={['info', 'warning', 'incident'].map((value) => ({ value }))} />
      <Select allowClear placeholder="规则" value={rule} onChange={setRule} className="filter-select" options={['failure_rate', 'consecutive_failures', 'high_latency'].map((value) => ({ value }))} />
      <Input placeholder="服务/scope" value={scope} onChange={(event) => setScope(event.target.value || undefined)} className="filter-input" />
    </Space>
  )

  return (
    <Card title="告警中心" extra={filters}>
      <Tabs
        items={[
          {
            key: 'events',
            label: '聚合事件',
            children: <Table<AlertEvent> size="small" rowKey="event_key" loading={alertEvents.isLoading} dataSource={alertEvents.data ?? []} columns={alertEventColumns} />,
          },
          {
            key: 'details',
            label: '明细告警',
            children: <Table<Alert> size="small" rowKey="id" loading={alerts.isLoading} dataSource={alerts.data ?? []} columns={alertColumns} />,
          },
        ]}
      />
    </Card>
  )
}

function StatCard(props: { title: string; value: number | string; precision?: number; suffix?: string }) {
  return (
    <Col xs={12} sm={8} lg={6} xl={3}>
      <Card className="stat-card">
        <Statistic title={props.title} value={props.value} precision={props.precision} suffix={props.suffix} />
      </Card>
    </Col>
  )
}

function serviceColumns(
  edit: (target: InstanceSummary) => void,
  setEnabled: (value: { id: number; enabled: boolean }) => void,
  remove: (id: number) => void,
): TableColumnsType<InstanceSummary> {
  return [
    { title: '健康状态', dataIndex: 'status', render: statusTag, width: 100 },
    { title: '实例', dataIndex: 'target_name', ellipsis: true },
    { title: '最近结果', width: 100, render: (_, row) => lastProbeTag(row) },
    { title: '最近状态码', dataIndex: 'last_status', width: 110, render: (value) => value || '-' },
    { title: '最近延迟', dataIndex: 'last_latency_ms', width: 100, render: (value) => `${value}ms` },
    { title: '1分钟成功率', width: 120, render: (_, row) => `${row.window_success_rate.toFixed(1)}%` },
    { title: '1分钟成功/失败', width: 135, render: (_, row) => `${row.window_success_count}/${row.window_failure_count}` },
    { title: '连续失败', dataIndex: 'consecutive_failures', width: 100 },
    { title: '累计探测', dataIndex: 'probe_count', width: 90 },
    { title: '间隔/超时', width: 120, render: (_, row) => `${row.interval_sec}s / ${row.timeout_ms}ms` },
    { title: '最近时间', dataIndex: 'last_probe_at', width: 180, render: formatTime },
    {
      title: '启用',
      width: 80,
      render: (_, row) => <Switch size="small" checked={row.enabled} onChange={(enabled) => setEnabled({ id: row.target_id, enabled })} />,
    },
    {
      title: '操作',
      width: 110,
      render: (_, row) => (
        <Space onClick={(event) => event.stopPropagation()}>
          <Button size="small" icon={<EditOutlined />} onClick={() => edit(row)} />
          <Button size="small" danger icon={<DeleteOutlined />} onClick={() => remove(row.target_id)} />
        </Space>
      ),
    },
  ]
}

const alertEventColumns: TableColumnsType<AlertEvent> = [
  { title: '级别', dataIndex: 'level', render: levelTag },
  { title: 'Scope', dataIndex: 'scope' },
  { title: '规则', dataIndex: 'rule_name' },
  { title: '影响实例', dataIndex: 'affected_count' },
  { title: '样例', dataIndex: 'sample_targets', ellipsis: true },
  { title: '消息', dataIndex: 'message', ellipsis: true },
  { title: '最后出现', dataIndex: 'last_seen_at', render: formatTime },
]

const alertColumns: TableColumnsType<Alert> = [
  { title: '级别', dataIndex: 'level', render: levelTag },
  { title: '服务', dataIndex: 'target_job' },
  { title: '实例', dataIndex: 'target_name' },
  { title: '规则', dataIndex: 'rule_name' },
  { title: '消息', dataIndex: 'message', ellipsis: true },
  { title: '时间', dataIndex: 'created_at', render: formatTime },
]

function levelTag(level: string) {
  const color = level === 'incident' ? 'red' : level === 'warning' ? 'orange' : 'blue'
  return <Tag color={color}>{level}</Tag>
}

function statusTag(status: string) {
  const colorMap: Record<string, string> = {
    healthy: 'success',
    warning: 'orange',
    incident: 'red',
    failing: 'error',
    partial: 'gold',
    pending: 'default',
    disabled: 'default',
    unknown: 'default',
  }
  const labelMap: Record<string, string> = {
    healthy: '健康',
    warning: '波动',
    incident: '事故',
    failing: '失败',
    partial: '部分运行',
    pending: '待探测',
    disabled: '已停用',
    unknown: '未知',
  }
  return <Tag color={colorMap[status] ?? 'default'}>{labelMap[status] ?? status}</Tag>
}

function lastProbeTag(row: Pick<InstanceSummary, 'last_probe_at' | 'last_success'>) {
  if (!row.last_probe_at) {
    return <Tag>无数据</Tag>
  }
  return row.last_success ? <Tag color="success">最近成功</Tag> : <Tag color="error">最近失败</Tag>
}

function healthLabel(incidents: number, failureRate: number) {
  if (incidents > 0) return '存在事故'
  if (failureRate > 0) return '需要关注'
  return '整体健康'
}

function formatTime(value?: string) {
  return value ? new Date(value).toLocaleString() : '-'
}

function parseEvent<T>(event: Event) {
  return JSON.parse((event as MessageEvent).data) as T
}

function dashboardTrendOption(points: Array<{ time: string; success_rate: number; average_latency_ms: number; p95_latency_ms: number }> = []) {
  return {
    tooltip: { trigger: 'axis' },
    legend: { top: 0 },
    grid: { left: 42, right: 16, top: 42, bottom: 32 },
    xAxis: { type: 'category', data: points.map((point) => new Date(point.time).toLocaleTimeString()) },
    yAxis: [
      { type: 'value', name: 'ms' },
      { type: 'value', name: '%' },
    ],
    series: [
      { name: '平均延迟', type: 'line', smooth: true, data: points.map((point) => Number(point.average_latency_ms.toFixed(1))) },
      { name: 'P95', type: 'line', smooth: true, data: points.map((point) => point.p95_latency_ms) },
      { name: '成功率', type: 'line', smooth: true, yAxisIndex: 1, data: points.map((point) => Number(point.success_rate.toFixed(1))) },
    ],
  }
}

function instancePointsOption(points: InstanceProbePoint[]) {
  return {
    tooltip: {
      trigger: 'axis',
      formatter: (params: Array<{ dataIndex: number }>) => {
        const point = points[params[0]?.dataIndex ?? 0]
        if (!point) return ''
        return `${new Date(point.checked_at).toLocaleTimeString()}<br/>延迟: ${point.latency_ms}ms<br/>状态码: ${point.status_code}<br/>${point.success ? '成功' : point.error_msg || '失败'}`
      },
    },
    grid: { left: 42, right: 16, top: 24, bottom: 32 },
    xAxis: { type: 'category', data: points.map((point) => new Date(point.checked_at).toLocaleTimeString()) },
    yAxis: { type: 'value', name: 'ms' },
    series: [
      {
        name: '延迟',
        type: 'line',
        smooth: true,
        symbolSize: 8,
        data: points.map((point) => ({
          value: point.latency_ms,
          itemStyle: { color: point.success ? '#52c41a' : '#ff4d4f' },
        })),
      },
    ],
  }
}

export default App
