const fileInput = document.querySelector("#demo-file");
const chooseFileButton = document.querySelector("#choose-file");
const clearFileButton = document.querySelector("#clear-file");
const dropzone = document.querySelector("#dropzone");
const fileChip = document.querySelector("#file-chip");
const fileName = document.querySelector("#file-name");
const fileSize = document.querySelector("#file-size");
const analyzeButton = document.querySelector("#analyze-button");
const formStatus = document.querySelector("#form-status");
const windowInput = document.querySelector("#window-seconds");
const windowValue = document.querySelector("#window-value");
const sampleInput = document.querySelector("#sample-interval");
const sampleValue = document.querySelector("#sample-value");
const results = document.querySelector("#results");
const resultMap = document.querySelector("#result-map");
const resultRounds = document.querySelector("#result-rounds");
const resultFile = document.querySelector("#result-file");
const warningBox = document.querySelector("#warning-box");
const warningText = document.querySelector("#warning-text");
const previewContent = document.querySelector("#preview-content");
const textTab = document.querySelector("#text-tab");
const jsonTab = document.querySelector("#json-tab");
const downloadTextButton = document.querySelector("#download-text");
const downloadJSONButton = document.querySelector("#download-json");
const newAnalysisButton = document.querySelector("#new-analysis");

let selectedFile = null;
let latestResult = null;
let activePreview = "text";

function formatBytes(bytes) {
  if (bytes < 1024 * 1024) return `${Math.max(1, Math.round(bytes / 1024))} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

function updateRange(input, output) {
  const min = Number(input.min);
  const max = Number(input.max);
  const value = Number(input.value);
  const progress = ((value - min) / (max - min)) * 100;
  input.style.background = `linear-gradient(90deg, var(--mint) 0%, var(--mint) ${progress}%, rgba(255,255,255,.12) ${progress}%, rgba(255,255,255,.12) 100%)`;
  output.textContent = `${value} 秒`;
}

function setStatus(message, isError = false) {
  formStatus.textContent = message;
  formStatus.classList.toggle("is-error", isError);
}

function setFile(file) {
  if (!file) return;
  if (!file.name.toLowerCase().endsWith(".dem")) {
    setStatus("请选择 .dem 格式的 Demo", true);
    return;
  }
  selectedFile = file;
  fileName.textContent = file.name;
  fileSize.textContent = formatBytes(file.size);
  fileChip.classList.remove("is-hidden");
  analyzeButton.disabled = false;
  setStatus("文件已就绪，可以开始转换");
}

function clearFile() {
  selectedFile = null;
  fileInput.value = "";
  fileChip.classList.add("is-hidden");
  analyzeButton.disabled = true;
  setStatus("先选择一个 Demo 文件");
}

function showPreview(type) {
  activePreview = type;
  const isText = type === "text";
  previewContent.textContent = latestResult ? (isText ? latestResult.text : latestResult.json) : "";
  textTab.classList.toggle("is-active", isText);
  jsonTab.classList.toggle("is-active", !isText);
  textTab.setAttribute("aria-selected", String(isText));
  jsonTab.setAttribute("aria-selected", String(!isText));
}

function download(content, name, type) {
  const blob = new Blob([content], { type });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = name;
  document.body.appendChild(link);
  link.click();
  link.remove();
  setTimeout(() => URL.revokeObjectURL(url), 0);
}

async function analyze() {
  if (!selectedFile) return;
  analyzeButton.disabled = true;
  setStatus("正在解析 Demo，请稍候…");
  const data = new FormData();
  data.append("demo", selectedFile);
  data.append("window_seconds", windowInput.value);
  data.append("sample_interval_seconds", sampleInput.value);

  try {
    const response = await fetch("/api/analyze", { method: "POST", body: data });
    const payload = await response.json();
    if (!response.ok) throw new Error(payload.error || "转换失败，请重试");
    latestResult = payload;
    resultMap.textContent = mapLabel(payload.map);
    resultRounds.textContent = `${payload.rounds} 回合`;
    resultFile.textContent = payload.file_name;
    warningBox.classList.toggle("is-hidden", !payload.warnings || payload.warnings.length === 0);
    warningText.textContent = payload.warnings ? payload.warnings.join(" ") : "";
    showPreview(activePreview);
    results.classList.remove("is-hidden");
    results.scrollIntoView({ behavior: "smooth", block: "start" });
    setStatus("转换完成");
  } catch (error) {
    setStatus(error.message || "转换失败，请重试", true);
  } finally {
    analyzeButton.disabled = !selectedFile;
  }
}

chooseFileButton.addEventListener("click", (event) => {
  event.stopPropagation();
  fileInput.click();
});
dropzone.addEventListener("click", () => fileInput.click());
dropzone.addEventListener("keydown", (event) => {
  if (event.key === "Enter" || event.key === " ") fileInput.click();
});
fileInput.addEventListener("change", () => setFile(fileInput.files[0]));
clearFileButton.addEventListener("click", clearFile);
analyzeButton.addEventListener("click", analyze);
windowInput.addEventListener("input", () => updateRange(windowInput, windowValue));
sampleInput.addEventListener("input", () => updateRange(sampleInput, sampleValue));
textTab.addEventListener("click", () => showPreview("text"));
jsonTab.addEventListener("click", () => showPreview("json"));
downloadTextButton.addEventListener("click", () => {
  if (latestResult) download(latestResult.text, latestResult.file_name.replace(/\.dem$/i, ".txt"), "text/plain;charset=utf-8");
});
downloadJSONButton.addEventListener("click", () => {
  if (latestResult) download(latestResult.json, latestResult.file_name.replace(/\.dem$/i, ".json"), "application/json;charset=utf-8");
});
newAnalysisButton.addEventListener("click", () => {
  results.classList.add("is-hidden");
  clearFile();
  window.scrollTo({ top: 0, behavior: "smooth" });
});

for (const eventName of ["dragenter", "dragover"]) {
  dropzone.addEventListener(eventName, (event) => {
    event.preventDefault();
    dropzone.classList.add("is-dragging");
  });
}
for (const eventName of ["dragleave", "drop"]) {
  dropzone.addEventListener(eventName, (event) => {
    event.preventDefault();
    dropzone.classList.remove("is-dragging");
  });
}
dropzone.addEventListener("drop", (event) => setFile(event.dataTransfer.files[0]));

updateRange(windowInput, windowValue);
updateRange(sampleInput, sampleValue);

function mapLabel(name) {
  const labels = { de_mirage: "Mirage", de_nuke: "Nuke" };
  return labels[name] || name;
}
