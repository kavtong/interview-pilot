import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { interviewAPI } from '../api';

export default function History() {
  const [interviews, setInterviews] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    interviewAPI.list()
      .then(data => setInterviews(data.list || []))
      .catch(() => {})
      .finally(() => setLoading(false));
  }, []);

  const statusLabels: Record<string, { text: string; color: string }> = {
    completed: { text: '已完成', color: 'bg-green-100 text-green-700' },
    in_progress: { text: '进行中', color: 'bg-blue-100 text-blue-700' },
    created: { text: '未开始', color: 'bg-gray-100 text-gray-700' },
    cancelled: { text: '已取消', color: 'bg-red-100 text-red-700' },
  };

  const roleLabels: Record<string, string> = {
    go_backend: '🔷 Go 后端',
    php_backend: '🐘 PHP 后端',
    frontend: '⚛️ 前端',
    fullstack: '🌐 全栈',
  };

  const diffLabels: Record<string, string> = {
    junior: '初级',
    mid: '中级',
    senior: '高级',
  };

  if (loading) {
    return <div className="min-h-[80vh] flex items-center justify-center"><p className="text-gray-500">加载中...</p></div>;
  }

  return (
    <div className="max-w-4xl mx-auto px-4 py-8">
      <h1 className="text-2xl font-bold text-gray-800 mb-6">📋 面试历史</h1>

      {interviews.length === 0 ? (
        <div className="text-center py-20">
          <div className="text-6xl mb-4">📝</div>
          <p className="text-gray-500 mb-4">还没有面试记录</p>
          <Link to="/" className="text-blue-600 hover:underline font-medium">开始第一次面试 →</Link>
        </div>
      ) : (
        <div className="space-y-3">
          {interviews.map((iv) => {
            const status = statusLabels[iv.status] || statusLabels.created;
            return (
              <div key={iv.id} className="bg-white rounded-xl shadow-sm p-5 flex items-center justify-between hover:shadow-md transition-shadow border border-gray-100">
                <div>
                  <div className="flex items-center gap-3 mb-1">
                    <span className="font-semibold text-gray-800">{roleLabels[iv.role_type] || iv.role_type}</span>
                    <span className="text-sm text-gray-500">{diffLabels[iv.difficulty] || iv.difficulty}</span>
                    <span className={`px-2 py-0.5 rounded-full text-xs font-medium ${status.color}`}>{status.text}</span>
                  </div>
                  <div className="text-sm text-gray-400">
                    {iv.created_at && new Date(iv.created_at).toLocaleString('zh-CN')}
                    {iv.duration_minutes && ` · ${iv.duration_minutes}分钟`}
                  </div>
                </div>
                <div className="flex gap-2">
                  {iv.status === 'completed' && (
                    <Link
                      to={`/report/${iv.id}`}
                      className="text-sm text-blue-600 hover:text-blue-800 border border-blue-200 px-4 py-2 rounded-lg hover:bg-blue-50 transition-colors"
                    >
                      查看报告
                    </Link>
                  )}
                  {iv.status === 'in_progress' && (
                    <Link
                      to={`/interview/${iv.id}`}
                      className="text-sm text-green-600 hover:text-green-800 border border-green-200 px-4 py-2 rounded-lg hover:bg-green-50 transition-colors"
                    >
                      继续面试
                    </Link>
                  )}
                </div>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
