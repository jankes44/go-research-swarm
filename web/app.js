const API_URL = 'http://localhost:8080';

let availableProviders = { openai: true, anthropic: true };

// On load: check which providers have API keys configured
fetch(`${API_URL}/providers`)
    .then(r => r.json())
    .then(data => {
        availableProviders = data;
        updateProviderWarning();
    })
    .catch(() => {});

document.getElementById('provider').addEventListener('change', updateProviderWarning);

function updateProviderWarning() {
    const provider = document.getElementById('provider').value;
    const warning = document.getElementById('providerWarning');
    warning.style.display = (provider === 'anthropic' && !availableProviders.anthropic) ? 'block' : 'none';
}

document.getElementById('startBtn').addEventListener('click', startResearch);
document.getElementById('topic').addEventListener('keypress', (e) => {
    if (e.key === 'Enter') startResearch();
});

async function startResearch() {
    const topic = document.getElementById('topic').value.trim();
    const provider = document.getElementById('provider').value;
    const errorDiv = document.getElementById('error');

    errorDiv.classList.remove('show');
    errorDiv.textContent = '';

    if (!topic) {
        showError('Please enter a research topic');
        return;
    }

    // Show pipeline, hide report
    document.getElementById('pipelineSection').style.display = 'block';
    document.getElementById('reportSection').style.display = 'none';
    resetPipeline();

    document.getElementById('startBtn').disabled = true;
    document.getElementById('topic').disabled = true;
    document.getElementById('provider').disabled = true;

    try {
        const response = await fetch(`${API_URL}/research`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ topic, provider })
        });

        if (!response.ok) {
            const data = await response.json();
            throw new Error(data.error || 'Failed to start research');
        }

        const data = await response.json();
        pollJobStatus(data.job_id);
    } catch (err) {
        showError(`Error: ${err.message}`);
        resetUI();
    }
}

async function pollJobStatus(jobId) {
    try {
        const response = await fetch(`${API_URL}/research/${jobId}`);
        if (!response.ok) throw new Error('Job not found');

        const job = await response.json();
        updatePipeline(job);

        if (job.status === 'done') {
            showReport(job.result);
            resetUI();
        } else if (job.status === 'error') {
            showError(`Research failed: ${job.error}`);
            resetUI();
        } else {
            // Poll again in 2 seconds
            setTimeout(() => pollJobStatus(jobId), 2000);
        }
    } catch (err) {
        showError(`Error polling status: ${err.message}`);
        resetUI();
    }
}

function updatePipeline(job) {
    const stageMap = {
        'researching': 'stage-research',
        'analyzing': 'stage-analysis',
        'writing': 'stage-writing'
    };

    // Update progress
    const progressFill = document.getElementById('progressFill');
    const progressText = document.getElementById('progressText');
    progressFill.style.width = job.progress_percent + '%';
    progressText.textContent = job.progress_percent + '%';

    // Update status text
    const statusText = document.getElementById('statusText');
    const statusMap = {
        'researching': '🔍 Gathering research data...',
        'analyzing': '📊 Analyzing findings...',
        'writing': '✍️ Writing final report...',
        'done': '✅ Research complete!'
    };
    statusText.textContent = statusMap[job.status] || job.status;

    // Reset stage status
    document.querySelectorAll('.stage').forEach(stage => {
        stage.classList.remove('active', 'complete');
    });

    // Mark stages as complete or active
    const stages = ['stage-research', 'stage-analysis', 'stage-writing'];
    stages.forEach((stageId, idx) => {
        const stage = document.getElementById(stageId);
        if (job.status === 'done') {
            stage.classList.add('complete');
        } else if (stageMap[job.status] === stageId) {
            stage.classList.add('active');
        } else if (stages.indexOf(stageMap[job.status] || '') > idx) {
            stage.classList.add('complete');
        }

        // Update status text
        const statusMap = {
            'research': 'Gathered',
            'analysis': 'Analyzed',
            'writing': 'Generated'
        };
        const shortName = stageId.split('-')[1];
        if (job.status === 'done' || stages.indexOf(stageMap[job.status] || '') > idx) {
            stage.querySelector('.stage-status').textContent = statusMap[shortName] + ' ✓';
        }
    });
}

function resetPipeline() {
    document.getElementById('progressFill').style.width = '0%';
    document.getElementById('progressText').textContent = '0%';
    document.getElementById('statusText').textContent = 'Initializing...';
    document.querySelectorAll('.stage').forEach(stage => {
        stage.classList.remove('active', 'complete');
        const statusDiv = stage.querySelector('.stage-status');
        const shortName = stage.id.split('-')[1];
        const defaultStatus = {
            'research': 'Gathering data...',
            'analysis': 'Analyzing...',
            'writing': 'Writing report...'
        };
        statusDiv.textContent = defaultStatus[shortName] || 'Processing...';
    });
}

function showReport(content) {
    document.getElementById('pipelineSection').style.display = 'none';
    document.getElementById('reportSection').style.display = 'block';

    const reportContent = document.getElementById('reportContent');
    reportContent.innerHTML = markdownToHtml(content);

    document.getElementById('downloadBtn').addEventListener('click', () => downloadReport(content));
    document.getElementById('copyBtn').addEventListener('click', () => copyToClipboard(content));
}

function markdownToHtml(md) {
    let html = md;
    // Headers
    html = html.replace(/^### (.*?)$/gim, '<h3>$1</h3>');
    html = html.replace(/^## (.*?)$/gim, '<h2>$1</h2>');
    html = html.replace(/^# (.*?)$/gim, '<h1>$1</h1>');
    // Bold
    html = html.replace(/\*\*(.*?)\*\*/gim, '<strong>$1</strong>');
    // Italic
    html = html.replace(/\*(.*?)\*/gim, '<em>$1</em>');
    // Code blocks
    html = html.replace(/```(.*?)```/gs, '<pre><code>$1</code></pre>');
    // Inline code
    html = html.replace(/`(.*?)`/gim, '<code>$1</code>');
    // Links
    html = html.replace(/\[(.*?)\]\((.*?)\)/gim, '<a href="$2" target="_blank">$1</a>');
    // Line breaks
    html = html.replace(/\n/gim, '<br>');
    // Bullet lists
    html = html.replace(/^\* (.*?)$/gim, '<li>$1</li>');
    html = html.replace(/(<li>.*<\/li>)/s, '<ul>$1</ul>');
    return html;
}

function downloadReport(content) {
    const element = document.createElement('a');
    element.setAttribute('href', 'data:text/markdown;charset=utf-8,' + encodeURIComponent(content));
    element.setAttribute('download', 'research-report.md');
    element.style.display = 'none';
    document.body.appendChild(element);
    element.click();
    document.body.removeChild(element);
}

function copyToClipboard(text) {
    navigator.clipboard.writeText(text).then(() => {
        const btn = document.getElementById('copyBtn');
        const originalText = btn.textContent;
        btn.textContent = '✅ Copied!';
        setTimeout(() => {
            btn.textContent = originalText;
        }, 2000);
    });
}

function showError(message) {
    const errorDiv = document.getElementById('error');
    errorDiv.textContent = message;
    errorDiv.classList.add('show');
}

function resetUI() {
    document.getElementById('startBtn').disabled = false;
    document.getElementById('topic').disabled = false;
    document.getElementById('provider').disabled = false;
}
