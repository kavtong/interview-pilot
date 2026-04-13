import { Link, useNavigate } from 'react-router-dom';
import { useState } from 'react';
import { interviewAPI } from '../api';

const ROLES = [
  { value: 'go_backend', label: 'Go 后端开发', icon: '🔷', desc: 'Goroutine、Channel、并发编程' },
  { value: 'php_backend', label: 'PHP 后端开发', icon: '🐘', desc: 'Laravel、MySQL、设计模式' },
  { value: 'frontend', label: '前端开发', icon: '⚛️', desc: 'React、TypeScript、性能优化' },
];

const DIFFICULTIES = [
  { value: 'junior', label: '初级', desc: '1-2年经验', color: 'bg-green-100 text-green-700' },
  { value: 'mid', label: '中级', desc: '3-5年经验', color: 'bg-yellow-100 text-yellow-700' },
  { value: 'senior', label: '高级', desc: '5年以上经验', color: 'bg-red-100 text-red-700' },
];

const STYLES = [
  { value: 'friendly', label: '😊 友好型', desc: '鼓励式，适合练习' },
  { value: 'serious', label: '😐 严肃型', desc: '专业严谨，注重深度' },
  { value: 'pressure', label: '😤 压力型', desc: '高压挑战，极限测试' },
];

export default function Home() {
  const navigate = useNavigate();
  const [roleType, setRoleType] = useState('go_backend');
  const [difficulty, setDifficulty] = useState('mid');
  const [style, setStyle] = useState('friendly');
  const [duration, setDuration] = useState(30);
  const [loading, setLoading] = useState(false);

  const user = localStorage.getItem('user');

  const startInterview = async () => {
    if (!user) {
      navigate('/login');
      return;
    }
    setLoading(true);
    try {
      const data = await interviewAPI.create({
        role_type: roleType,
        difficulty,
        interviewer_style: style,
        duration_minutes: duration,
      });
      navigate(`/interview/${data.interview_id}`);
    } catch (err: any) {
      alert(err.message || '创建面试失败');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div>
      {/* Hero Section */}
      <section className="relative overflow-hidden bg-gradient-to-br from-blue-600 via-purple-600 to-indigo-700 text-white">
        <div className="absolute inset-0 bg-black/10" />
        <div className="relative max-w-7xl mx-auto px-4 py-20 sm:py-28 text-center">
          <h1 className="text-4xl sm:text-6xl font-extrabold mb-6 leading-tight">
            AI 面试官
            <span className="block text-2xl sm:text-3xl mt-2 font-normal text-blue-200">
              让每一次面试准备都有「真人」陪练
            </span>
          </h1>
          <p className="text-lg sm:text-xl text-blue-100 max-w-2xl mx-auto mb-10">
            模拟真实技术面试全流程，AI 智能追问、实时代码评测、多维度评估报告
          </p>
          <div className="flex flex-wrap justify-center gap-4">
            <button
              onClick={startInterview}
              disabled={loading}
              className="bg-white text-blue-600 px-8 py-3 rounded-xl font-bold text-lg hover:shadow-2xl transition-all disabled:opacity-50"
            >
              {loading ? '创建中...' : '🚀 开始模拟面试'}
            </button>
            {!user && (
              <Link
                to="/register"
                className="border-2 border-white/30 text-white px-8 py-3 rounded-xl font-bold text-lg hover:bg-white/10 transition-all"
              >
                免费注册
              </Link>
            )}
          </div>
        </div>
        {/* Decorative elements */}
        <div className="absolute top-10 left-10 w-72 h-72 bg-purple-400/20 rounded-full blur-3xl" />
        <div className="absolute bottom-10 right-10 w-96 h-96 bg-blue-400/20 rounded-full blur-3xl" />
      </section>

      {/* Config Section */}
      <section className="max-w-5xl mx-auto px-4 -mt-8">
        <div className="bg-white rounded-2xl shadow-xl p-6 sm:p-8">
          <h2 className="text-2xl font-bold text-gray-800 mb-6">⚙️ 配置你的面试</h2>

          {/* Role Selection */}
          <div className="mb-8">
            <h3 className="text-sm font-semibold text-gray-500 uppercase mb-3">选择岗位方向</h3>
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
              {ROLES.map(r => (
                <button
                  key={r.value}
                  onClick={() => setRoleType(r.value)}
                  className={`p-4 rounded-xl border-2 text-left transition-all ${
                    roleType === r.value
                      ? 'border-blue-500 bg-blue-50 shadow-md'
                      : 'border-gray-200 hover:border-gray-300'
                  }`}
                >
                  <span className="text-2xl">{r.icon}</span>
                  <div className="font-semibold mt-2">{r.label}</div>
                  <div className="text-xs text-gray-500 mt-1">{r.desc}</div>
                </button>
              ))}
            </div>
          </div>

          {/* Difficulty */}
          <div className="mb-8">
            <h3 className="text-sm font-semibold text-gray-500 uppercase mb-3">选择难度</h3>
            <div className="flex gap-3">
              {DIFFICULTIES.map(d => (
                <button
                  key={d.value}
                  onClick={() => setDifficulty(d.value)}
                  className={`px-6 py-3 rounded-xl font-medium transition-all ${
                    difficulty === d.value
                      ? `${d.color} ring-2 ring-offset-2 ring-current shadow-md`
                      : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
                  }`}
                >
                  {d.label}
                  <span className="block text-xs mt-0.5 opacity-75">{d.desc}</span>
                </button>
              ))}
            </div>
          </div>

          {/* Style */}
          <div className="mb-8">
            <h3 className="text-sm font-semibold text-gray-500 uppercase mb-3">面试官风格</h3>
            <div className="flex gap-3">
              {STYLES.map(s => (
                <button
                  key={s.value}
                  onClick={() => setStyle(s.value)}
                  className={`px-5 py-3 rounded-xl font-medium transition-all ${
                    style === s.value
                      ? 'bg-purple-100 text-purple-700 ring-2 ring-offset-2 ring-purple-400 shadow-md'
                      : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
                  }`}
                >
                  {s.label}
                  <span className="block text-xs mt-0.5 opacity-75">{s.desc}</span>
                </button>
              ))}
            </div>
          </div>

          {/* Duration */}
          <div className="mb-8">
            <h3 className="text-sm font-semibold text-gray-500 uppercase mb-3">
              面试时长: <span className="text-blue-600">{duration} 分钟</span>
            </h3>
            <input
              type="range"
              min="15"
              max="60"
              step="15"
              value={duration}
              onChange={e => setDuration(Number(e.target.value))}
              className="w-full accent-blue-500"
            />
            <div className="flex justify-between text-xs text-gray-400 mt-1">
              <span>15分钟</span>
              <span>30分钟</span>
              <span>45分钟</span>
              <span>60分钟</span>
            </div>
          </div>

          {/* Start Button */}
          <button
            onClick={startInterview}
            disabled={loading}
            className="w-full bg-gradient-to-r from-blue-500 to-purple-600 text-white py-4 rounded-xl font-bold text-lg hover:shadow-xl transition-all disabled:opacity-50"
          >
            {loading ? '⏳ 正在创建面试...' : '🎯 开始面试'}
          </button>
        </div>
      </section>

      {/* Features Section */}
      <section className="max-w-7xl mx-auto px-4 py-20">
        <h2 className="text-3xl font-bold text-center text-gray-800 mb-12">
          为什么选择 InterviewPilot？
        </h2>
        <div className="grid grid-cols-1 md:grid-cols-3 gap-8">
          {[
            { icon: '🤖', title: 'AI 智能追问', desc: '不是固定题库轮播，AI面试官根据你的回答动态调整，模拟真实面试的追问场景' },
            { icon: '💻', title: '在线代码评测', desc: '内置代码编辑器，支持Go/PHP/JS/Python，提交后即时运行并展示结果' },
            { icon: '📊', title: '多维度评估报告', desc: '技术能力、编码能力、系统设计、沟通表达四维评分，精准定位薄弱环节' },
          ].map((f, i) => (
            <div key={i} className="bg-white rounded-2xl p-8 shadow-sm hover:shadow-lg transition-shadow border border-gray-100">
              <div className="text-4xl mb-4">{f.icon}</div>
              <h3 className="text-xl font-bold text-gray-800 mb-2">{f.title}</h3>
              <p className="text-gray-600">{f.desc}</p>
            </div>
          ))}
        </div>
      </section>

      {/* Footer */}
      <footer className="bg-gray-900 text-gray-400 py-8 text-center text-sm">
        <p>InterviewPilot — AI 面试官模拟系统 | Powered by TRAE SOLO</p>
        <p className="mt-1">TRAE × 脉脉「AI无限职场」SOLO 挑战赛参赛作品</p>
      </footer>
    </div>
  );
}
