import { useState, useRef } from 'react'
import MonacoEditor from '@monaco-editor/react'

interface Props {
  onOpenInEditor: (content: string, definition?: string) => void
}

interface ConvertResult {
  artifact_yaml: string
  artifact_type: string
  source_filename: string
  validation_passed?: boolean
  validation_errors?: string[]
}

export default function Convert({ onOpenInEditor }: Props) {
  const [file, setFile] = useState<File | null>(null)
  const [layer, setLayer] = useState('control-catalog')
  const [loading, setLoading] = useState(false)
  const [result, setResult] = useState<ConvertResult | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [dragOver, setDragOver] = useState(false)
  const inputRef = useRef<HTMLInputElement>(null)

  const handleFile = (f: File) => {
    setFile(f)
    setResult(null)
    setError(null)
  }

  const handleConvert = async () => {
    if (!file) return
    setLoading(true)
    setResult(null)
    setError(null)

    const formData = new FormData()
    formData.append('file', file)
    formData.append('layer', layer)

    try {
      const resp = await fetch('/api/convert', { method: 'POST', body: formData })
      const data = await resp.json()
      if (data.error) {
        setError(data.error)
      } else {
        setResult(data)
      }
    } catch (err) {
      setError((err as Error).message)
    } finally {
      setLoading(false)
    }
  }

  const handleCopy = () => {
    if (result) navigator.clipboard.writeText(result.artifact_yaml)
  }

  const handleDownload = () => {
    if (!result) return
    const blob = new Blob([result.artifact_yaml], { type: 'text/yaml' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${result.source_filename.replace(/\.[^.]+$/, '')}-gemara.yaml`
    a.click()
    URL.revokeObjectURL(url)
  }

  return (
    <div className="h-full overflow-auto">
      {!result ? (
        <div className="max-w-2xl mx-auto py-16 px-6">
          <div className="text-center mb-8">
            <h2 className="text-2xl font-semibold text-white mb-2">Convert to Gemara</h2>
            <p className="text-slate-400">Upload a document and convert it into a Gemara artifact using AI</p>
          </div>

          <div
            onDragOver={e => { e.preventDefault(); setDragOver(true) }}
            onDragLeave={() => setDragOver(false)}
            onDrop={e => { e.preventDefault(); setDragOver(false); if (e.dataTransfer.files[0]) handleFile(e.dataTransfer.files[0]) }}
            onClick={() => inputRef.current?.click()}
            className={`border-2 border-dashed rounded-xl p-12 text-center cursor-pointer transition-colors ${
              dragOver
                ? 'border-cyan-400 bg-cyan-900/20'
                : file
                  ? 'border-emerald-600 bg-emerald-900/10'
                  : 'border-[#475569] hover:border-slate-400 bg-[#1e293b]'
            }`}
          >
            <input
              ref={inputRef}
              type="file"
              accept=".pdf,.csv,.docx,.doc"
              className="hidden"
              onChange={e => { if (e.target.files?.[0]) handleFile(e.target.files[0]) }}
            />
            {file ? (
              <div>
                <div className="text-4xl mb-3">
                  {file.name.endsWith('.pdf') ? '📄' : file.name.endsWith('.csv') ? '📊' : '📝'}
                </div>
                <p className="text-slate-200 font-medium">{file.name}</p>
                <p className="text-slate-500 text-sm mt-1">{(file.size / 1024).toFixed(1)} KB</p>
              </div>
            ) : (
              <div>
                <div className="text-4xl mb-3 text-slate-500">📁</div>
                <p className="text-slate-300">Drop a file here or click to browse</p>
                <p className="text-slate-500 text-sm mt-1">Supports PDF, CSV, DOCX</p>
              </div>
            )}
          </div>

          <div className="mt-6 flex items-center gap-4">
            <div className="flex-1">
              <label className="block text-sm text-slate-400 mb-1.5">Target Layer</label>
              <select
                value={layer}
                onChange={e => setLayer(e.target.value)}
                className="w-full bg-[#0f172a] border border-[#475569] text-slate-200 text-sm rounded px-3 py-2 focus:outline-none focus:border-cyan-500"
              >
                <option value="control-catalog">Control Catalog (Layer 2)</option>
                <option value="guidance-catalog">Guidance Catalog (Layer 1)</option>
              </select>
            </div>
            <div className="pt-6">
              <button
                onClick={handleConvert}
                disabled={!file || loading}
                className="bg-cyan-600 hover:bg-cyan-500 disabled:bg-slate-600 disabled:text-slate-400 text-white font-medium rounded px-8 py-2 transition-colors flex items-center gap-2"
              >
                {loading && <span className="spinner" />}
                {loading ? 'Converting...' : 'Convert'}
              </button>
            </div>
          </div>

          {loading && (
            <div className="mt-8 text-center">
              <p className="text-slate-400 text-sm pulse">Extracting compliance data from your document...</p>
              <p className="text-slate-500 text-xs mt-2">This may take a minute for large documents</p>
            </div>
          )}

          {error && (
            <div className="mt-6 bg-red-900/30 border border-red-700 rounded-lg p-4">
              <p className="text-red-400 text-sm">{error}</p>
            </div>
          )}
        </div>
      ) : (
        <div className="flex flex-col h-full">
          <div className="flex items-center justify-between px-4 py-2.5 bg-[#1e293b] border-b border-[#334155]">
            <div className="flex items-center gap-4">
              <h3 className="text-sm font-medium text-slate-200">
                {result.artifact_type} — {result.source_filename}
              </h3>
              {result.validation_passed !== undefined && (
                <span className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-medium ${
                  result.validation_passed
                    ? 'bg-emerald-900/50 text-emerald-400 border border-emerald-700'
                    : 'bg-red-900/50 text-red-400 border border-red-700'
                }`}>
                  <span className={`w-1.5 h-1.5 rounded-full ${result.validation_passed ? 'bg-emerald-400' : 'bg-red-400'}`} />
                  {result.validation_passed ? 'Valid' : 'Invalid'}
                </span>
              )}
            </div>
            <div className="flex items-center gap-2">
              <button
                onClick={handleCopy}
                className="bg-[#334155] hover:bg-[#475569] text-slate-200 text-sm rounded px-3 py-1.5 transition-colors"
              >
                Copy
              </button>
              <button
                onClick={handleDownload}
                className="bg-[#334155] hover:bg-[#475569] text-slate-200 text-sm rounded px-3 py-1.5 transition-colors"
              >
                Download
              </button>
              <button
                onClick={() => onOpenInEditor(result.artifact_yaml, `#${result.artifact_type}`)}
                className="bg-cyan-600 hover:bg-cyan-500 text-white text-sm font-medium rounded px-3 py-1.5 transition-colors"
              >
                Open in Editor
              </button>
              <button
                onClick={() => { setResult(null); setFile(null) }}
                className="text-slate-400 hover:text-slate-200 text-sm px-3 py-1.5 transition-colors"
              >
                New
              </button>
            </div>
          </div>
          {result.validation_errors && result.validation_errors.length > 0 && (
            <div className="px-4 py-2 bg-red-900/20 border-b border-red-800/50">
              <p className="text-xs text-red-400 font-medium mb-1">Validation errors:</p>
              {result.validation_errors.map((e, i) => (
                <p key={i} className="text-xs text-red-300 font-mono">{e}</p>
              ))}
            </div>
          )}
          <div className="flex-1">
            <MonacoEditor
              height="100%"
              language="yaml"
              theme="vs-dark"
              value={result.artifact_yaml}
              options={{
                readOnly: true,
                minimap: { enabled: false },
                wordWrap: 'on',
                fontSize: 14,
                fontFamily: "'JetBrains Mono', monospace",
                padding: { top: 16 },
                scrollBeyondLastLine: false,
                lineNumbers: 'on',
                tabSize: 2,
              }}
            />
          </div>
        </div>
      )}
    </div>
  )
}
