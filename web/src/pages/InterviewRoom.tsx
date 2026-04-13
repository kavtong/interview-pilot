import { useEffect, useState, useRef, useCallback } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { createInterviewWS } from '../api';
import Editor from '@monaco-editor/react';

interface Message {
  id: number;
  role: string;
  type: string;
  content: string;
  created_at: string;
}

interface TimerData {
  remaining_seconds: number;
}

export default function InterviewRoom() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const wsRef = useRef<WebSocket | null>(null);
  const messagesEndRef = useRef<HTMLDivElement>(null);
  const [messages, setMessages] = useState<Message[]>([]);
  const [inputValue, setInputValue] = useState('');
  const [codeValue, setCodeValue] = useState('');
  const [language, setLanguage] = useState('go');
  const [phase, setPhase] = useState('intro');
  const [remainingTime, setRemainingTime] = useState(0);
  const [connected, setConnected] = useState(false);
  const [showCodeEditor, setShowCodeEditor] = useState(false);
  const [codeResult, setCodeResult] = useState<any>(null);
  const [currentQuestionId, setCurrentQuestionId] = useState(0);
  const [starterCode, setStarterCode] = useState('');

  const formatTime = (seconds: number) => {
    const m = Math.floor(seconds / 60);
    const s = seconds % 60;
    return `${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}`;
  };

  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  };

  useEffect(() => {
    scrollToBottom();
  }, [messages]);

  const addMessage = useCallback((role: string, type: string, content: string) => {
    setMessages(prev => [...prev, {
      id: Date.now(),
      role,
      type,
      content,
      created_at: new Date().toISOString(),
    }]);
  }, []);

  useEffect(() => {
    if (!id) return;

    const ws = createInterviewWS(Number(id));
    wsRef.current = ws;

    ws.onopen = () => {
      setConnected(true);
      addMessage('system', 'text', '📡 已连接到面试官，面试即将开始...');
    };

    ws.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);

        switch (data.type) {
          case 'interview_start':
            addMessage('interviewer', 'text', data.data.content);
            setPhase(data.data.phase || 'intro');
            setRemainingTime(data.data.time_limit || 1800);
            break;

          case 'question_follow':
            addMessage('interviewer', 'text', data.data.content);
            setPhase(data.data.phase || phase);
            break;

          case 'question_next':
            addMessage('interviewer', data.data.type === 'coding' ? 'question' : 'text', data.data.content);
            setPhase(data.data.phase || 'knowledge');
            setCurrentQuestionId(data.data.question_id || 0);
            if (data.data.language) setLanguage(data.data.language);
            if (data.data.starter_code) {
              setStarterCode(data.data.starter_code);
              setCodeValue(data.data.starter_code);
              setShowCodeEditor(true);
            }
            break;

          case 'code_result':
            setCodeResult(data.data);
            addMessage('system', 'result',
              data.data.error
                ? `❌ 执行错误: ${data.data.error}`
                : `✅ 执行成功 (${data.data.execution_time})\n${data.data.output}`
            );
            if (data.data.test_results?.length > 0) {
              const passed = data.data.test_results.filter((t: any) => t.passed).length;
              const total = data.data.test_results.length;
              addMessage('system', 'result', `📊 测试结果: ${passed}/${total} 通过`);
            }
            break;

          case 'interview_end':
            addMessage('system', 'text', '🏁 面试已结束！正在生成报告...');
            ws.close();
            setTimeout(() => navigate(`/report/${id}`), 2000);
            break;

          case 'report_ready':
            addMessage('system', 'text', `📋 报告已生成！综合评分: ${data.data.overall_score}/10`);
            break;

          case 'timer_sync':
            setRemainingTime(data.data.remaining_seconds);
            break;

          case 'error':
            addMessage('system', 'text', `⚠️ ${data.data.message}`);
            break;
        }
      } catch (e) {
        console.error('Failed to parse message:', e);
      }
    };

    ws.onclose = () => {
      setConnected(false);
    };

    ws.onerror = () => {
      addMessage('system', 'text', '❌ 连接失败，请检查网络后刷新页面');
    };

    return () => {
      ws.close();
    };
  }, [id]);

  const sendMessage = () => {
    if (!wsRef.current || !inputValue.trim()) return;

    addMessage('candidate', 'text', inputValue);
    wsRef.current.send(JSON.stringify({
      type: 'answer_submit',
      data: { content: inputValue, question_id: currentQuestionId },
      timestamp: Date.now() / 1000,
    }));
    setInputValue('');
  };

  const submitCode = () => {
    if (!wsRef.current || !codeValue.trim()) return;

    addMessage('candidate', 'code', `[${language.toUpperCase()} 代码已提交]`);
    wsRef.current.send(JSON.stringify({
      type: 'code_submit',
      data: { code: codeValue, language, question_id: currentQuestionId },
      timestamp: Date.now() / 1000,
    }));
  };

  const skipQuestion = () => {
    if (!wsRef.current) return;
    wsRef.current.send(JSON.stringify({
      type: 'next_question',
      data: {},
      timestamp: Date.now() / 1000,
    }));
  };

  const endInterview = () => {
    if (!wsRef.current) return;
    if (confirm('确定要结束面试吗？')) {
      wsRef.current.send(JSON.stringify({
        type: 'end_interview',
        data: {},
        timestamp: Date.now() / 1000,
      }));
    }
  };

  const phaseLabels: Record<string, string> = {
    intro: '🗣️ 自我介绍',
    knowledge: '📚 基础知识',
    coding: '💻 编程题',
    system_design: '🏗️ 系统设计',
    qa: '❓ 反问环节',
  };

  return (
    <div className="h-screen flex flex-col bg-gray-100">
      {/* Top Bar */}
      <div className="bg-white shadow-sm px-4 py-3 flex items-center justify-between flex-shrink-0">
        <div className="flex items-center gap-4">
          <div className={`w-3 h-3 rounded-full ${connected ? 'bg-green-500' : 'bg-red-500'}`} />
          <span className="font-semibold text-gray-700">AI 面试进行中</span>
          <span className="px-3 py-1 bg-blue-100 text-blue-700 rounded-full text-xs font-medium">
            {phaseLabels[phase] || phase}
          </span>
        </div>
        <div className="flex items-center gap-4">
          <div className={`font-mono text-lg font-bold ${remainingTime < 300 ? 'text-red-500' : 'text-gray-700'}`}>
            ⏱️ {formatTime(remainingTime)}
          </div>
          <button onClick={skipQuestion} className="text-sm text-gray-500 hover:text-blue-600 border border-gray-300 px-3 py-1 rounded-lg">
            跳过此题
          </button>
          <button onClick={endInterview} className="text-sm text-red-500 hover:text-red-700 border border-red-300 px-3 py-1 rounded-lg">
            结束面试
          </button>
        </div>
      </div>

      {/* Main Content */}
      <div className="flex-1 flex overflow-hidden">
        {/* Chat Panel */}
        <div className="flex-1 flex flex-col">
          <div className="flex-1 overflow-y-auto p-4 space-y-4">
            {messages.map((msg) => (
              <div key={msg.id} className={`flex ${msg.role === 'candidate' ? 'justify-end' : msg.role === 'system' ? 'justify-center' : 'justify-start'}`}>
                <div className={`max-w-[80%] rounded-2xl px-4 py-3 ${
                  msg.role === 'candidate'
                    ? 'bg-blue-500 text-white rounded-br-md'
                    : msg.role === 'system'
                    ? 'bg-gray-200 text-gray-600 text-sm italic rounded-md'
                    : 'bg-white text-gray-800 shadow-sm border border-gray-100 rounded-bl-md'
                }`}>
                  {msg.role === 'interviewer' && (
                    <div className="text-xs text-blue-500 font-semibold mb-1">AI 面试官</div>
                  )}
                  {msg.type === 'code' ? (
                    <pre className="text-sm whitespace-pre-wrap font-mono">{msg.content}</pre>
                  ) : (
                    <div className="whitespace-pre-wrap">{msg.content}</div>
                  )}
                </div>
              </div>
            ))}
            <div ref={messagesEndRef} />
          </div>

          {/* Input Area */}
          <div className="bg-white border-t px-4 py-3 flex-shrink-0">
            <div className="flex gap-2">
              <input
                type="text"
                value={inputValue}
                onChange={e => setInputValue(e.target.value)}
                onKeyDown={e => e.key === 'Enter' && sendMessage()}
                placeholder="输入你的回答..."
                className="flex-1 px-4 py-3 rounded-xl bg-gray-100 border-0 focus:ring-2 focus:ring-blue-500 outline-none"
                disabled={!connected}
              />
              <button
                onClick={sendMessage}
                disabled={!connected || !inputValue.trim()}
                className="bg-blue-500 text-white px-6 py-3 rounded-xl font-medium hover:bg-blue-600 transition-colors disabled:opacity-50"
              >
                发送
              </button>
            </div>
          </div>
        </div>

        {/* Code Editor Panel */}
        <div className={`${showCodeEditor ? 'w-[50%]' : 'w-0'} transition-all duration-300 overflow-hidden border-l border-gray-200 bg-gray-50 flex flex-col`}>
          {showCodeEditor && (
            <>
              <div className="bg-white px-4 py-2 border-b flex items-center justify-between flex-shrink-0">
                <div className="flex items-center gap-2">
                  <select
                    value={language}
                    onChange={e => setLanguage(e.target.value)}
                    className="text-sm border rounded-lg px-2 py-1"
                  >
                    <option value="go">Go</option>
                    <option value="php">PHP</option>
                    <option value="javascript">JavaScript</option>
                    <option value="python">Python</option>
                  </select>
                  <span className="text-sm text-gray-500">代码编辑器</span>
                </div>
                <button
                  onClick={submitCode}
                  className="bg-green-500 text-white px-4 py-1.5 rounded-lg text-sm font-medium hover:bg-green-600 transition-colors"
                >
                  ▶ 运行代码
                </button>
              </div>
              <div className="flex-1">
                <Editor
                  height="100%"
                  language={language}
                  value={codeValue}
                  onChange={(val) => setCodeValue(val || '')}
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
              {codeResult && (
                <div className="bg-gray-900 text-green-400 p-3 text-sm font-mono max-h-40 overflow-y-auto flex-shrink-0">
                  {codeResult.error ? (
                    <span className="text-red-400">{codeResult.error}</span>
                  ) : (
                    <pre>{codeResult.output}</pre>
                  )}
                  {codeResult.test_results?.map((t: any, i: number) => (
                    <div key={i} className={t.passed ? 'text-green-400' : 'text-red-400'}>
                      测试{i + 1}: {t.passed ? '✅ 通过' : '❌ 失败'}
                      {t.expected && ` (期望: ${t.expected}, 实际: ${t.actual})`}
                    </div>
                  ))}
                </div>
              )}
            </>
          )}
        </div>
      </div>

      {/* Toggle Code Editor Button */}
      {!showCodeEditor && (
        <button
          onClick={() => setShowCodeEditor(true)}
          className="fixed right-4 bottom-20 bg-gray-800 text-white w-12 h-12 rounded-full shadow-lg flex items-center justify-center hover:bg-gray-700 transition-colors"
          title="打开代码编辑器"
        >
          💻
        </button>
      )}
    </div>
  );
}
