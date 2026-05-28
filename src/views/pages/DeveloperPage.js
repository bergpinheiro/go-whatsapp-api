export default {
    name: 'DeveloperPage',
    inject: ['appState'],
    template: `
    <div>
        <div class="gowa-page-header">
            <h1>Developer</h1>
            <p>API documentation, headers and integration helpers.</p>
        </div>

        <div class="gowa-panel">
            <h2 class="gowa-panel-title">Swagger UI</h2>
            <p style="margin:0 0 0.75rem;color:var(--text-muted);font-size:0.875rem;">
                Interactive REST documentation with try-it-out support.
            </p>
            <a class="gowa-btn gowa-btn-primary" :href="appState.docsPath" target="_blank" rel="noopener">Open /docs</a>
        </div>

        <div class="gowa-panel">
            <h2 class="gowa-panel-title">Request headers</h2>
            <pre style="margin:0;padding:0.75rem;background:var(--surface-hover);border:1px solid var(--border);border-radius:var(--radius);overflow:auto;font-size:0.8125rem;">X-API-Key: gowa_...
X-Device-Id: {{ appState.selectedDeviceId || 'your-device-id' }}
Content-Type: application/json</pre>
        </div>

        <div class="gowa-panel">
            <h2 class="gowa-panel-title">WebSocket</h2>
            <p style="margin:0;color:var(--text-muted);font-size:0.875rem;">
                Connect to <code>{{ appState.wsExample }}</code> after selecting a device.
            </p>
        </div>
    </div>
    `,
};
