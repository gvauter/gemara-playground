import { useState, useCallback } from 'react'
import Editor from './components/Editor'
import Learn from './components/Learn'
import Convert from './components/Convert'

type Tab = 'editor' | 'learn' | 'convert'

export default function App() {
  const [activeTab, setActiveTab] = useState<Tab>('editor')
  const [editorContent, setEditorContent] = useState<string>('')
  const [editorDefinition, setEditorDefinition] = useState<string>('#ControlCatalog')

  const loadInEditor = useCallback((content: string, definition?: string) => {
    setEditorContent(content)
    if (definition) setEditorDefinition(definition)
    setActiveTab('editor')
  }, [])

  const tabs: { id: Tab; label: string }[] = [
    { id: 'editor', label: 'Editor' },
    { id: 'learn', label: 'Learn' },
    { id: 'convert', label: 'Convert' },
  ]

  return (
    <div className="h-screen flex flex-col">
      <header className="bg-[#1e293b] border-b border-[#334155] px-6 py-0 flex items-center justify-between shrink-0">
        <div className="flex items-center gap-3">
          <h1 className="text-lg font-semibold text-white tracking-tight">
            <span className="text-cyan-400">Gemara</span> Playground
          </h1>
        </div>
        <nav className="flex">
          {tabs.map(tab => (
            <button
              key={tab.id}
              onClick={() => setActiveTab(tab.id)}
              className={`px-5 py-3.5 text-sm font-medium transition-colors relative ${
                activeTab === tab.id
                  ? 'text-cyan-400'
                  : 'text-slate-400 hover:text-slate-200'
              }`}
            >
              {tab.label}
              {activeTab === tab.id && (
                <span className="absolute bottom-0 left-0 right-0 h-0.5 bg-cyan-400" />
              )}
            </button>
          ))}
        </nav>
        <div className="w-[180px]" />
      </header>

      <main className="flex-1 overflow-hidden">
        {activeTab === 'editor' && (
          <Editor
            content={editorContent}
            onContentChange={setEditorContent}
            definition={editorDefinition}
            onDefinitionChange={setEditorDefinition}
          />
        )}
        {activeTab === 'learn' && (
          <Learn onLoadInEditor={loadInEditor} />
        )}
        {activeTab === 'convert' && (
          <Convert onOpenInEditor={loadInEditor} />
        )}
      </main>
    </div>
  )
}
