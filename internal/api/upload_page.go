package api

import "net/http"

const uploadPageHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Clipper Upload Test</title>
  <style>
    :root {
      --bg: #f5f7fb;
      --surface: #ffffff;
      --text: #152033;
      --muted: #5f6b7a;
      --primary: #0a7cff;
      --border: #dbe3ef;
      --ok: #0d8f4f;
      --error: #c33d3d;
    }
    * { box-sizing: border-box; }
    body {
      margin: 0;
      font-family: ui-sans-serif, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
      color: var(--text);
      background: linear-gradient(180deg, #eef4ff 0%, var(--bg) 220px);
    }
    .wrap {
      max-width: 880px;
      margin: 0 auto;
      padding: 24px;
    }
    .card {
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: 12px;
      padding: 20px;
      box-shadow: 0 10px 30px rgba(19, 35, 67, 0.06);
    }
    h1 {
      margin: 0 0 6px;
      font-size: 28px;
    }
    p {
      margin: 0 0 16px;
      color: var(--muted);
    }
    .row {
      display: flex;
      gap: 8px;
      flex-wrap: wrap;
      margin-bottom: 12px;
    }
    .btn {
      border: 1px solid var(--primary);
      background: var(--primary);
      color: #fff;
      border-radius: 8px;
      padding: 10px 14px;
      font-size: 14px;
      cursor: pointer;
    }
    .btn.secondary {
      background: #fff;
      color: var(--primary);
    }
    .btn:disabled {
      opacity: 0.6;
      cursor: not-allowed;
    }
    input[type="file"] {
      width: 100%;
      border: 1px dashed var(--border);
      border-radius: 8px;
      padding: 12px;
      background: #fcfdff;
      margin-bottom: 12px;
    }
    input[type="text"] {
      flex: 1;
      min-width: 280px;
      border: 1px solid var(--border);
      border-radius: 8px;
      padding: 10px 12px;
      background: #fcfdff;
      font-size: 14px;
      color: var(--text);
    }
    .status {
      margin: 8px 0 16px;
      font-size: 14px;
      color: var(--muted);
    }
    .status.ok { color: var(--ok); }
    .status.error { color: var(--error); }
    pre {
      margin: 0;
      border: 1px solid var(--border);
      border-radius: 8px;
      background: #0e1525;
      color: #e9f0ff;
      padding: 12px;
      font-size: 12px;
      line-height: 1.45;
      overflow: auto;
      min-height: 120px;
      max-height: 420px;
    }
    code {
      background: #edf3ff;
      border-radius: 5px;
      padding: 2px 5px;
    }
  </style>
</head>
<body>
  <main class="wrap">
    <section class="card">
      <h1>Clipper Upload Test</h1>
      <p>Upload manual para testar a API e acompanhar o processamento.</p>

      <form id="upload-form">
        <input id="video-file" name="video" type="file" accept="video/*" required />
        <div class="row">
          <button id="upload-btn" class="btn" type="submit">Upload video</button>
          <button id="job-btn" class="btn secondary" type="button" disabled>Get job</button>
          <button id="candidates-btn" class="btn secondary" type="button" disabled>Get candidates</button>
          <button id="clips-btn" class="btn secondary" type="button" disabled>Get clips</button>
        </div>
        <div class="row">
          <input id="clip-id" type="text" placeholder="Cole o clip_id para baixar" />
          <button id="download-clip-btn" class="btn secondary" type="button" disabled>Download by ID</button>
          <button id="download-first-btn" class="btn secondary" type="button" disabled>Download first clip</button>
        </div>
      </form>

      <div id="status" class="status">Ready.</div>
      <p>Video ID atual: <code id="video-id">-</code></p>
      <pre id="output">{}</pre>
    </section>
  </main>

  <script>
    const form = document.getElementById("upload-form");
    const fileInput = document.getElementById("video-file");
    const uploadBtn = document.getElementById("upload-btn");
    const jobBtn = document.getElementById("job-btn");
    const candidatesBtn = document.getElementById("candidates-btn");
    const clipsBtn = document.getElementById("clips-btn");
    const clipIdInput = document.getElementById("clip-id");
    const downloadClipBtn = document.getElementById("download-clip-btn");
    const downloadFirstBtn = document.getElementById("download-first-btn");
    const statusEl = document.getElementById("status");
    const outputEl = document.getElementById("output");
    const videoIdEl = document.getElementById("video-id");

    let currentVideoID = "";
    let pollTimer = null;
    let lastClips = [];

    function setStatus(text, type) {
      statusEl.textContent = text;
      statusEl.className = "status" + (type ? " " + type : "");
    }

    function setOutput(data) {
      outputEl.textContent = JSON.stringify(data, null, 2);
    }

    function setVideoID(id) {
      currentVideoID = id || "";
      videoIdEl.textContent = currentVideoID || "-";
      const enabled = Boolean(currentVideoID);
      jobBtn.disabled = !enabled;
      candidatesBtn.disabled = !enabled;
      clipsBtn.disabled = !enabled;
      lastClips = [];
      clipIdInput.value = "";
      refreshDownloadButtons();
    }

    function refreshDownloadButtons() {
      const clipID = clipIdInput.value.trim();
      const firstClip = getFirstDownloadableClip();
      downloadClipBtn.disabled = clipID.length === 0;
      downloadFirstBtn.disabled = !firstClip;
    }

    function getFirstDownloadableClip() {
      if (!Array.isArray(lastClips) || lastClips.length === 0) {
        return null;
      }
      return lastClips.find(function(clip) {
        return clip && clip.id && clip.status === "ready";
      }) || lastClips.find(function(clip) {
        return clip && clip.id;
      }) || null;
    }

    function downloadClipByID(clipID) {
      if (!clipID) return;
      const url = "/clips/" + encodeURIComponent(clipID) + "/download";
      window.open(url, "_blank");
    }

    function stopPolling() {
      if (pollTimer) {
        clearInterval(pollTimer);
        pollTimer = null;
      }
    }

    async function requestJSON(url, options) {
      const response = await fetch(url, options);
      let data = null;

      try {
        data = await response.json();
      } catch (_) {
        data = { error: "invalid JSON response" };
      }

      if (!response.ok) {
        const message = data && data.error ? data.error : "request failed";
        throw new Error(message);
      }
      return data;
    }

    async function getJobStatus() {
      if (!currentVideoID) return;
      const data = await requestJSON("/videos/" + currentVideoID + "/job");
      setOutput(data);
      return data;
    }

    async function getClips() {
      if (!currentVideoID) {
        throw new Error("video ID ausente");
      }
      const data = await requestJSON("/videos/" + currentVideoID + "/clips");
      setOutput(data);
      lastClips = Array.isArray(data) ? data : [];
      if (lastClips.length > 0 && !clipIdInput.value.trim()) {
        clipIdInput.value = lastClips[0].id || "";
      }
      refreshDownloadButtons();
      return data;
    }

    function startPolling() {
      stopPolling();
      pollTimer = setInterval(async function() {
        try {
          const job = await getJobStatus();
          if (!job || !job.status) return;

          setStatus("Job: " + job.status + " | Step: " + (job.step || "-"));
          if (job.status === "completed" || job.status === "failed") {
            stopPolling();
            setStatus("Job finalizado: " + job.status, job.status === "completed" ? "ok" : "error");
          }
        } catch (err) {
          stopPolling();
          setStatus("Erro no polling: " + err.message, "error");
        }
      }, 2500);
    }

    form.addEventListener("submit", async function(event) {
      event.preventDefault();

      const file = fileInput.files[0];
      if (!file) {
        setStatus("Selecione um arquivo de video.", "error");
        return;
      }

      uploadBtn.disabled = true;
      stopPolling();
      setStatus("Enviando video...");

      try {
        const body = new FormData();
        body.append("video", file);

        const result = await requestJSON("/videos", {
          method: "POST",
          body: body
        });

        setOutput(result);
        const id = result && result.video ? result.video.id : "";
        setVideoID(id);
        setStatus("Upload concluido. Iniciando polling do job...", "ok");
        startPolling();
      } catch (err) {
        setStatus("Falha no upload: " + err.message, "error");
      } finally {
        uploadBtn.disabled = false;
      }
    });

    jobBtn.addEventListener("click", async function() {
      try {
        setStatus("Consultando job...");
        const data = await getJobStatus();
        setStatus("Job consultado: " + (data.status || "-"), "ok");
      } catch (err) {
        setStatus("Erro ao consultar job: " + err.message, "error");
      }
    });

    candidatesBtn.addEventListener("click", async function() {
      if (!currentVideoID) return;
      try {
        setStatus("Consultando candidatos...");
        const data = await requestJSON("/videos/" + currentVideoID + "/candidates");
        setOutput(data);
        setStatus("Candidatos carregados.", "ok");
      } catch (err) {
        setStatus("Erro ao consultar candidatos: " + err.message, "error");
      }
    });

    clipsBtn.addEventListener("click", async function() {
      if (!currentVideoID) return;
      try {
        setStatus("Consultando clipes...");
        await getClips();
        setStatus("Clipes carregados.", "ok");
      } catch (err) {
        setStatus("Erro ao consultar clipes: " + err.message, "error");
      }
    });

    clipIdInput.addEventListener("input", function() {
      refreshDownloadButtons();
    });

    downloadClipBtn.addEventListener("click", function() {
      const clipID = clipIdInput.value.trim();
      if (!clipID) {
        setStatus("Informe um clip_id para download.", "error");
        return;
      }
      setStatus("Abrindo download do clipe " + clipID + "...", "ok");
      downloadClipByID(clipID);
    });

    downloadFirstBtn.addEventListener("click", async function() {
      try {
        if (lastClips.length === 0 && currentVideoID) {
          setStatus("Carregando clipes antes do download...");
          await getClips();
        }

        const firstClip = getFirstDownloadableClip();
        if (!firstClip) {
          setStatus("Nenhum clipe disponível para download.", "error");
          return;
        }

        clipIdInput.value = firstClip.id;
        refreshDownloadButtons();
        setStatus("Abrindo download do primeiro clipe...", "ok");
        downloadClipByID(firstClip.id);
      } catch (err) {
        setStatus("Erro ao baixar primeiro clipe: " + err.message, "error");
      }
    });

    refreshDownloadButtons();
  </script>
</body>
</html>
`

// UploadPage serves a simple HTML page to manually test video uploads.
func (h *Handler) UploadPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(uploadPageHTML))
}
