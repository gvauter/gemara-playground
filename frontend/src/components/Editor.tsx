import { useState, useCallback } from 'react'
import MonacoEditor from '@monaco-editor/react'

interface Props {
  content: string
  onContentChange: (value: string) => void
  definition: string
  onDefinitionChange: (value: string) => void
}

interface ValidationResult {
  valid: boolean
  errors?: string[]
  message: string
}

const definitions = [
  '#ControlCatalog',
  '#GuidanceCatalog',
  '#Policy',
  '#EvaluationLog',
  '#EnforcementLog',
  '#ThreatCatalog',
  '#RiskCatalog',
  '#CapabilityCatalog',
  '#VectorCatalog',
  '#MappingDocument',
]

export default function Editor({ content, onContentChange, definition, onDefinitionChange }: Props) {
  const [validation, setValidation] = useState<ValidationResult | null>(null)
  const [loading, setLoading] = useState(false)
  const [shared, setShared] = useState<string | null>(null)

  const handleValidate = useCallback(async () => {
    if (!content.trim()) return
    setLoading(true)
    setValidation(null)
    try {
      const resp = await fetch('/api/validate', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ content, definition }),
      })
      const data = await resp.json()
      if (data.error) {
        setValidation({ valid: false, errors: [data.error], message: data.error })
      } else {
        setValidation(data)
      }
    } catch (err) {
      setValidation({ valid: false, errors: [(err as Error).message], message: 'Request failed' })
    } finally {
      setLoading(false)
    }
  }, [content, definition])

  const handleShare = useCallback(async () => {
    try {
      const resp = await fetch('/api/share', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ content, definition }),
      })
      const data = await resp.json()
      if (data.url) {
        await navigator.clipboard.writeText(data.url)
        setShared(data.url)
        setTimeout(() => setShared(null), 3000)
      }
    } catch {
      // ignore
    }
  }, [content, definition])

  return (
    <div className="flex h-full">
      <div className="flex-1 flex flex-col border-r border-[#334155]">
        <div className="flex items-center gap-3 px-4 py-2.5 bg-[#1e293b] border-b border-[#334155]">
          <select
            value={definition}
            onChange={e => onDefinitionChange(e.target.value)}
            className="bg-[#0f172a] border border-[#475569] text-slate-200 text-sm rounded px-3 py-1.5 focus:outline-none focus:border-cyan-500"
          >
            {definitions.map(d => (
              <option key={d} value={d}>{d.replace('#', '')}</option>
            ))}
          </select>
          <button
            onClick={handleValidate}
            disabled={loading || !content.trim()}
            className="bg-cyan-600 hover:bg-cyan-500 disabled:bg-slate-600 disabled:text-slate-400 text-white text-sm font-medium rounded px-4 py-1.5 transition-colors flex items-center gap-2"
          >
            {loading && <span className="spinner" />}
            Validate
          </button>
          <button
            onClick={handleShare}
            className="bg-[#334155] hover:bg-[#475569] text-slate-200 text-sm font-medium rounded px-4 py-1.5 transition-colors"
          >
            {shared ? 'Copied!' : 'Share'}
          </button>
        </div>
        <div className="flex-1">
          <MonacoEditor
            height="100%"
            language="yaml"
            theme="vs-dark"
            value={content}
            onChange={v => onContentChange(v || '')}
            options={{
              minimap: { enabled: false },
              wordWrap: 'on',
              fontSize: 14,
              fontFamily: "'JetBrains Mono', monospace",
              padding: { top: 16 },
              scrollBeyondLastLine: false,
              renderLineHighlight: 'line',
              lineNumbers: 'on',
              tabSize: 2,
            }}
          />
        </div>
      </div>

      <div className="w-[420px] bg-[#1e293b] flex flex-col shrink-0">
        <div className="px-4 py-3 border-b border-[#334155]">
          <h2 className="text-sm font-semibold text-slate-300">Validation</h2>
        </div>
        <div className="flex-1 overflow-auto p-4">
          {!validation && !loading && (
            <div className="text-slate-500 text-sm">
              <p>Write or paste a Gemara artifact in the editor, select the artifact type, and click <strong className="text-slate-400">Validate</strong>.</p>
              <p className="mt-3">The artifact will be validated against the Gemara CUE schema via the gemara-mcp server.</p>
            </div>
          )}
          {loading && (
            <div className="flex items-center gap-3 text-slate-400 text-sm">
              <span className="spinner" />
              Validating...
            </div>
          )}
          {validation && (
            <div>
              <div className={`inline-flex items-center gap-2 px-3 py-1.5 rounded-full text-sm font-medium ${
                validation.valid
                  ? 'bg-emerald-900/50 text-emerald-400 border border-emerald-700'
                  : 'bg-red-900/50 text-red-400 border border-red-700'
              }`}>
                <span className={`w-2 h-2 rounded-full ${validation.valid ? 'bg-emerald-400' : 'bg-red-400'}`} />
                {validation.valid ? 'PASSED' : 'FAILED'}
              </div>
              <p className="text-sm text-slate-400 mt-3">
                Definition: <code className="text-cyan-400">{definition}</code>
              </p>
              {validation.errors && validation.errors.length > 0 && (
                <div className="mt-4">
                  <h3 className="text-sm font-medium text-red-400 mb-2">Errors ({validation.errors.length})</h3>
                  <ul className="space-y-2">
                    {validation.errors.map((err, i) => (
                      <li key={i} className="text-sm text-slate-300 bg-[#0f172a] rounded p-3 font-mono break-all">
                        {err}
                      </li>
                    ))}
                  </ul>
                </div>
              )}
              {validation.valid && (
                <p className="mt-4 text-sm text-emerald-400">
                  The artifact is valid according to the Gemara schema.
                </p>
              )}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
