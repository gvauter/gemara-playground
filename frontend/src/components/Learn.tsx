import { useState, useEffect } from 'react'
import MonacoEditor from '@monaco-editor/react'

interface ExampleSummary {
  id: string
  title: string
  description: string
  type: string
}

interface ExampleFull extends ExampleSummary {
  content: string
}

interface Props {
  onLoadInEditor: (content: string, definition?: string) => void
}

export default function Learn({ onLoadInEditor }: Props) {
  const [examples, setExamples] = useState<ExampleSummary[]>([])
  const [selected, setSelected] = useState<ExampleFull | null>(null)
  const [schemaContent, setSchemaContent] = useState<string | null>(null)
  const [lexiconContent, setLexiconContent] = useState<string | null>(null)
  const [view, setView] = useState<'example' | 'schema' | 'lexicon'>('example')
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    fetch('/api/examples')
      .then(r => r.json())
      .then(setExamples)
      .catch(() => {})
  }, [])

  const loadExample = async (id: string) => {
    setLoading(true)
    setView('example')
    try {
      const resp = await fetch(`/api/examples/${id}`)
      const data = await resp.json()
      setSelected(data)
    } catch {
      // ignore
    } finally {
      setLoading(false)
    }
  }

  const loadSchema = async () => {
    setView('schema')
    if (schemaContent) return
    setLoading(true)
    try {
      const resp = await fetch('/api/schema')
      const data = await resp.json()
      setSchemaContent(data.content)
    } catch {
      setSchemaContent('Failed to load schema')
    } finally {
      setLoading(false)
    }
  }

  const loadLexicon = async () => {
    setView('lexicon')
    if (lexiconContent) return
    setLoading(true)
    try {
      const resp = await fetch('/api/lexicon')
      const data = await resp.json()
      setLexiconContent(data.content)
    } catch {
      setLexiconContent('Failed to load lexicon')
    } finally {
      setLoading(false)
    }
  }

  const typeBadgeColor = (type: string) => {
    switch (type) {
      case 'ControlCatalog': return 'bg-blue-900/50 text-blue-400 border-blue-700'
      case 'GuidanceCatalog': return 'bg-purple-900/50 text-purple-400 border-purple-700'
      case 'Policy': return 'bg-amber-900/50 text-amber-400 border-amber-700'
      default: return 'bg-slate-700 text-slate-300 border-slate-600'
    }
  }

  return (
    <div className="flex h-full">
      <div className="w-[320px] bg-[#1e293b] border-r border-[#334155] flex flex-col shrink-0 overflow-auto">
        <div className="px-4 py-3 border-b border-[#334155]">
          <h2 className="text-sm font-semibold text-slate-300">Examples</h2>
        </div>
        <div className="flex-1 overflow-auto">
          {examples.map(ex => (
            <button
              key={ex.id}
              onClick={() => loadExample(ex.id)}
              className={`w-full text-left px-4 py-3 border-b border-[#334155]/50 hover:bg-[#334155]/50 transition-colors ${
                selected?.id === ex.id && view === 'example' ? 'bg-[#334155]/70' : ''
              }`}
            >
              <div className="flex items-center gap-2 mb-1">
                <span className="text-sm font-medium text-slate-200">{ex.title}</span>
              </div>
              <span className={`inline-block text-xs px-2 py-0.5 rounded border ${typeBadgeColor(ex.type)}`}>
                {ex.type}
              </span>
              <p className="text-xs text-slate-500 mt-1.5">{ex.description}</p>
            </button>
          ))}
        </div>
        <div className="border-t border-[#334155]">
          <div className="px-4 py-3 border-b border-[#334155]">
            <h2 className="text-sm font-semibold text-slate-300">Reference</h2>
          </div>
          <button
            onClick={loadSchema}
            className={`w-full text-left px-4 py-3 text-sm hover:bg-[#334155]/50 transition-colors ${
              view === 'schema' ? 'bg-[#334155]/70 text-cyan-400' : 'text-slate-400'
            }`}
          >
            Schema Definitions
          </button>
          <button
            onClick={loadLexicon}
            className={`w-full text-left px-4 py-3 text-sm hover:bg-[#334155]/50 transition-colors ${
              view === 'lexicon' ? 'bg-[#334155]/70 text-cyan-400' : 'text-slate-400'
            }`}
          >
            Lexicon
          </button>
        </div>
      </div>

      <div className="flex-1 flex flex-col">
        {loading && (
          <div className="flex-1 flex items-center justify-center">
            <span className="spinner" />
          </div>
        )}

        {!loading && view === 'example' && selected && (
          <>
            <div className="flex items-center justify-between px-4 py-2.5 bg-[#1e293b] border-b border-[#334155]">
              <div className="flex items-center gap-3">
                <h3 className="text-sm font-medium text-slate-200">{selected.title}</h3>
                <span className={`text-xs px-2 py-0.5 rounded border ${typeBadgeColor(selected.type)}`}>
                  {selected.type}
                </span>
              </div>
              <button
                onClick={() => onLoadInEditor(selected.content, `#${selected.type}`)}
                className="bg-cyan-600 hover:bg-cyan-500 text-white text-sm font-medium rounded px-4 py-1.5 transition-colors"
              >
                Open in Editor
              </button>
            </div>
            <div className="flex-1">
              <MonacoEditor
                height="100%"
                language="yaml"
                theme="vs-dark"
                value={selected.content}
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
          </>
        )}

        {!loading && view === 'schema' && schemaContent && (
          <>
            <div className="px-4 py-2.5 bg-[#1e293b] border-b border-[#334155]">
              <h3 className="text-sm font-medium text-slate-200">Gemara Schema Definitions</h3>
            </div>
            <div className="flex-1">
              <MonacoEditor
                height="100%"
                language="go"
                theme="vs-dark"
                value={schemaContent}
                options={{
                  readOnly: true,
                  minimap: { enabled: false },
                  wordWrap: 'on',
                  fontSize: 13,
                  fontFamily: "'JetBrains Mono', monospace",
                  padding: { top: 16 },
                  scrollBeyondLastLine: false,
                  lineNumbers: 'on',
                }}
              />
            </div>
          </>
        )}

        {!loading && view === 'lexicon' && lexiconContent && (
          <>
            <div className="px-4 py-2.5 bg-[#1e293b] border-b border-[#334155]">
              <h3 className="text-sm font-medium text-slate-200">Gemara Lexicon</h3>
            </div>
            <div className="flex-1">
              <MonacoEditor
                height="100%"
                language="yaml"
                theme="vs-dark"
                value={lexiconContent}
                options={{
                  readOnly: true,
                  minimap: { enabled: false },
                  wordWrap: 'on',
                  fontSize: 13,
                  fontFamily: "'JetBrains Mono', monospace",
                  padding: { top: 16 },
                  scrollBeyondLastLine: false,
                  lineNumbers: 'on',
                }}
              />
            </div>
          </>
        )}

        {!loading && view === 'example' && !selected && (
          <div className="flex-1 flex items-center justify-center text-slate-500 text-sm">
            Select an example from the sidebar to get started
          </div>
        )}
      </div>
    </div>
  )
}
