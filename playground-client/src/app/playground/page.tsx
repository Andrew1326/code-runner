'use client';

import { useState, useEffect } from 'react';
import { useAuth } from '@/contexts/AuthContext';
import { useRouter } from 'next/navigation';
import Editor from '@monaco-editor/react';
import { codeAPI } from '@/lib/api';
import { useWebSocket } from '@/hooks/useWebSocket';
import toast from 'react-hot-toast';

const LANGUAGES = [
  { value: 'javascript', label: 'JavaScript', defaultCode: 'console.log("Hello, World!");' },
  { value: 'python', label: 'Python', defaultCode: 'print("Hello, World!")' },
  { value: 'go', label: 'Go', defaultCode: 'package main\n\nimport "fmt"\n\nfunc main() {\n    fmt.Println("Hello, World!")\n}' },
  { value: 'java', label: 'Java', defaultCode: 'public class Main {\n    public static void main(String[] args) {\n        System.out.println("Hello, World!");\n    }\n}' },
  { value: 'cpp', label: 'C++', defaultCode: '#include <iostream>\n\nint main() {\n    std::cout << "Hello, World!" << std::endl;\n    return 0;\n}' },
  { value: 'c', label: 'C', defaultCode: '#include <stdio.h>\n\nint main() {\n    printf("Hello, World!\\n");\n    return 0;\n}' },
  { value: 'rust', label: 'Rust', defaultCode: 'fn main() {\n    println!("Hello, World!");\n}' },
];

export default function PlaygroundPage() {
  const { user, logout, isLoading } = useAuth();
  const router = useRouter();
  const [language, setLanguage] = useState(LANGUAGES[0].value);
  const [code, setCode] = useState(LANGUAGES[0].defaultCode);
  const [output, setOutput] = useState('');
  const [isExecuting, setIsExecuting] = useState(false);
  const [showHistory, setShowHistory] = useState(false);
  const [history, setHistory] = useState<any[]>([]);
  const [currentExecutionId, setCurrentExecutionId] = useState<string | null>(null);

  // WebSocket connection
  const token = typeof window !== 'undefined' ? localStorage.getItem('token') : null;
  const { isConnected, lastMessage } = useWebSocket(token);

  useEffect(() => {
    if (!isLoading && !user) {
      router.push('/login');
    }
  }, [user, isLoading, router]);

  useEffect(() => {
    if (showHistory) {
      fetchHistory();
    }
  }, [showHistory]);

  // Handle WebSocket messages
  useEffect(() => {
    if (lastMessage && lastMessage.type === 'execution_complete') {
      const { execution_id, output: execOutput, error, status } = lastMessage.data;

      // Only update if this is the current execution
      if (execution_id === currentExecutionId) {
        setIsExecuting(false);

        if (status === 'error') {
          setOutput(`Error:\n${error || 'Unknown error occurred'}`);
          toast.error('Code execution failed');
        } else {
          setOutput(execOutput || 'Code executed successfully with no output.');
          toast.success('Code executed successfully!');
        }

        setCurrentExecutionId(null);

        if (showHistory) {
          fetchHistory();
        }
      }
    }
  }, [lastMessage, currentExecutionId, showHistory]);

  const fetchHistory = async () => {
    try {
      const response = await codeAPI.getHistory();
      setHistory(response.data.executions || []);
    } catch (error) {
      toast.error('Failed to fetch history');
    }
  };

  const handleLanguageChange = (newLanguage: string) => {
    const lang = LANGUAGES.find((l) => l.value === newLanguage);
    if (lang) {
      setLanguage(newLanguage);
      setCode(lang.defaultCode);
      setOutput('');
    }
  };

  const handleExecute = async () => {
    if (!isConnected) {
      toast.error('WebSocket not connected. Please wait...');
      return;
    }

    setIsExecuting(true);
    setOutput('Queued for execution...');

    try {
      const response = await codeAPI.execute({ language, code });
      const { execution_id, status } = response.data as any;

      if (execution_id) {
        setCurrentExecutionId(execution_id);
        setOutput(`Running... (Execution ID: ${execution_id.substring(0, 8)}...)`);
        toast('Code queued for execution', { icon: '⏳' });
      } else {
        // Fallback to old sync behavior if no execution_id
        setIsExecuting(false);
        setOutput('Execution completed but no result received');
      }
    } catch (error: any) {
      setIsExecuting(false);
      setOutput(`Failed to execute code:\n${error.response?.data?.error || error.message}`);
      toast.error('Execution failed');
      setCurrentExecutionId(null);
    }
  };

  const loadFromHistory = (execution: any) => {
    setLanguage(execution.language);
    setCode(execution.code);
    setOutput(execution.error || execution.output);
    setShowHistory(false);
  };

  if (isLoading || !user) {
    return (
      <div className="flex items-center justify-center min-h-screen">
        <div className="text-xl">Loading...</div>
      </div>
    );
  }

  return (
    <div className="flex flex-col h-screen bg-gray-900">
      <header className="flex items-center justify-between px-6 py-4 bg-gray-800 border-b border-gray-700">
        <div className="flex items-center gap-4">
          <h1 className="text-2xl font-bold text-white">Code Playground</h1>
          <div className="flex items-center gap-2">
            <div className={`w-2 h-2 rounded-full ${isConnected ? 'bg-green-500' : 'bg-red-500'}`} />
            <span className="text-xs text-gray-400">
              {isConnected ? 'Connected' : 'Disconnected'}
            </span>
          </div>
        </div>
        <div className="flex items-center gap-4">
          <span className="text-gray-300">Welcome, {user.username}</span>
          <button
            onClick={() => setShowHistory(!showHistory)}
            className="px-4 py-2 text-sm text-white bg-gray-700 rounded hover:bg-gray-600"
          >
            {showHistory ? 'Hide History' : 'Show History'}
          </button>
          <button
            onClick={logout}
            className="px-4 py-2 text-sm text-white bg-red-600 rounded hover:bg-red-700"
          >
            Logout
          </button>
        </div>
      </header>

      <div className="flex flex-1 overflow-hidden">
        {showHistory && (
          <div className="w-80 bg-gray-800 border-r border-gray-700 overflow-y-auto">
            <div className="p-4">
              <h2 className="text-lg font-semibold text-white mb-4">Execution History</h2>
              {history.length === 0 ? (
                <p className="text-gray-400">No history yet</p>
              ) : (
                <div className="space-y-2">
                  {history.map((exec) => (
                    <div
                      key={exec.id}
                      onClick={() => loadFromHistory(exec)}
                      className="p-3 bg-gray-700 rounded cursor-pointer hover:bg-gray-600"
                    >
                      <div className="flex items-center justify-between mb-1">
                        <span className="text-sm font-medium text-white">{exec.language}</span>
                        <span
                          className={`text-xs px-2 py-1 rounded ${
                            exec.status === 'success' ? 'bg-green-600' : 'bg-red-600'
                          }`}
                        >
                          {exec.status}
                        </span>
                      </div>
                      <p className="text-xs text-gray-400 truncate">{exec.code.substring(0, 50)}...</p>
                      <p className="text-xs text-gray-500 mt-1">
                        {new Date(exec.created_at).toLocaleString()}
                      </p>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </div>
        )}

        <div className="flex flex-col flex-1">
          <div className="flex items-center gap-4 px-6 py-3 bg-gray-800 border-b border-gray-700">
            <label className="text-white font-medium">Language:</label>
            <select
              value={language}
              onChange={(e) => handleLanguageChange(e.target.value)}
              className="px-3 py-2 bg-gray-700 text-white rounded focus:outline-none focus:ring-2 focus:ring-blue-500"
            >
              {LANGUAGES.map((lang) => (
                <option key={lang.value} value={lang.value}>
                  {lang.label}
                </option>
              ))}
            </select>
            <button
              onClick={handleExecute}
              disabled={isExecuting || !isConnected}
              className="px-6 py-2 ml-auto text-white bg-green-600 rounded hover:bg-green-700 focus:outline-none focus:ring-2 focus:ring-green-500 disabled:opacity-50 disabled:cursor-not-allowed"
              title={!isConnected ? 'WebSocket not connected' : ''}
            >
              {isExecuting ? 'Executing...' : isConnected ? 'Run Code' : 'Connecting...'}
            </button>
          </div>

          <div className="flex flex-1 overflow-hidden">
            <div className="flex-1 border-r border-gray-700">
              <Editor
                height="100%"
                language={language}
                value={code}
                onChange={(value) => setCode(value || '')}
                theme="vs-dark"
                options={{
                  minimap: { enabled: false },
                  fontSize: 14,
                  lineNumbers: 'on',
                  scrollBeyondLastLine: false,
                  automaticLayout: true,
                }}
              />
            </div>

            <div className="w-1/3 bg-gray-800 overflow-y-auto">
              <div className="p-4">
                <h2 className="text-lg font-semibold text-white mb-2">Output</h2>
                <pre className="text-sm text-gray-300 whitespace-pre-wrap font-mono">
                  {output || 'Run your code to see output here...'}
                </pre>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
