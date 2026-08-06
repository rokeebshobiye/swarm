function commandCenter() {
  return {
    token: localStorage.getItem('agentPlatformToken') || '',
    health: {},
    operations: [],
    statusCounts: {},
    taskCounts: {},
    agentCounts: {},
    selected: null,
    tab: 'tasks',
    events: [],
    artifacts: [],
    auditEvents: [],
    error: '',
    auditError: '',
    lastUpdated: null,
    agents: [
      { id: 'orion', name: 'Orion', role: 'Orchestrator', initial: 'O', color: '#58e6ff' },
      { id: 'atlas', name: 'Atlas', role: 'Architect', initial: 'A', color: '#a78bfa' },
      { id: 'nova', name: 'Nova', role: 'Backend', initial: 'N', color: '#60a5fa' },
      { id: 'luna', name: 'Luna', role: 'Frontend', initial: 'L', color: '#f0abfc' },
      { id: 'sentinel', name: 'Sentinel', role: 'Reviewer', initial: 'S', color: '#fb7185' },
      { id: 'forge', name: 'Forge', role: 'DevOps', initial: 'F', color: '#facc15' },
      { id: 'hermes', name: 'Hermes', role: 'Docs', initial: 'H', color: '#4ade80' }
    ],
    init() {
      this.refresh();
      setInterval(() => this.refresh(false), 5000);
    },
    headers() {
      return this.token ? { Authorization: 'Bearer ' + this.token } : {};
    },
    saveToken() {
      localStorage.setItem('agentPlatformToken', this.token);
      this.refresh();
    },
    async refresh(selectFirst = true) {
      this.error = '';
      try {
        this.health = await this.get('/healthz', false);
        const ops = await this.get('/operations?limit=40', true);
        this.operations = ops.operations || [];
        this.statusCounts = ops.status_counts || {};
        this.taskCounts = ops.task_counts || {};
        this.agentCounts = ops.agent_counts || {};
        this.lastUpdated = new Date();
        if (selectFirst && !this.selected && this.operations.length) this.select(this.operations[0]);
        if (this.selected) {
          const latest = this.operations.find(item => item.workflow.id === this.selected.workflow.id);
          if (latest) this.selected = latest;
        }
      } catch (err) {
        this.error = err.message;
      }
    },
    select(operation) {
      this.selected = operation;
      this.tab = 'tasks';
      this.events = [];
      this.artifacts = [];
      this.auditError = '';
    },
    async loadEvents() {
      this.tab = 'events';
      if (!this.selected) return;
      const data = await this.get('/workflows/' + this.selected.workflow.id + '/events', true);
      this.events = data.events || [];
    },
    async loadArtifacts() {
      this.tab = 'artifacts';
      if (!this.selected) return;
      const data = await this.get('/workflows/' + this.selected.workflow.id + '/artifacts', true);
      this.artifacts = data.artifacts || [];
    },
    async loadAudit() {
      this.tab = 'audit';
      this.auditError = '';
      try {
        const data = await this.get('/audit/events', true);
        this.auditEvents = data.events || [];
      } catch (err) {
        this.auditError = err.message;
      }
    },
    async get(path, auth) {
      const response = await fetch(path, { headers: auth ? this.headers() : {} });
      const text = await response.text();
      const data = text ? JSON.parse(text) : {};
      if (!response.ok) throw new Error((data && data.error) || response.statusText);
      return data;
    },
    activeTaskCount() {
      return (this.taskCounts.queued || 0) + (this.taskCounts.running || 0) + (this.taskCounts.retry_scheduled || 0);
    },
    attentionCount() {
      return (this.taskCounts.failed || 0) + (this.taskCounts.dead_lettered || 0) + (this.statusCounts.failed || 0);
    },
    agentCount(agent) {
      return this.agentCounts[agent] || 0;
    },
    agentName(agent) {
      const match = this.agents.find(item => item.id === agent);
      return match ? match.name : agent;
    },
    healthSummary() {
      if (!this.health.status) return 'Waiting for platform telemetry';
      return `${this.health.store_driver || 'store'} / ${this.health.queue_driver || 'queue'} / ${this.health.memory_driver || 'memory'}`;
    },
    shortId(id) {
      return id ? id.slice(0, 12) : '';
    },
    timeAgo(value) {
      if (!value) return '—';
      const then = new Date(value);
      const seconds = Math.max(1, Math.floor((Date.now() - then.getTime()) / 1000));
      if (seconds < 60) return seconds + 's ago';
      const minutes = Math.floor(seconds / 60);
      if (minutes < 60) return minutes + 'm ago';
      const hours = Math.floor(minutes / 60);
      if (hours < 24) return hours + 'h ago';
      return Math.floor(hours / 24) + 'd ago';
    },
    lastUpdatedLabel() {
      return this.lastUpdated ? 'updated ' + this.timeAgo(this.lastUpdated.toISOString()) : 'waiting';
    },
    json(value) {
      return JSON.stringify(value, null, 2);
    }
  };
}
