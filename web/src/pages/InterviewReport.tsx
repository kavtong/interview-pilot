import { useEffect, useState } from 'react';
import { useParams, Link } from 'react-router-dom';
import { interviewAPI } from '../api';
import { Radar } from 'react-chartjs-2';
import {
  Chart as ChartJS,
  RadialLinearScale,
  PointElement,
  LineElement,
  Filler,
  Tooltip,
  Legend,
} from 'chart.js';

ChartJS.register(RadialLinearScale, PointElement, LineElement, Filler, Tooltip, Legend);

export default function InterviewReport() {
  const { id } = useParams<{ id: string }>();
  const [report, setReport] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!id) return;
    setLoading(true);
    interviewAPI.getReport(Number(id))
      .then(setReport)
      .catch(err => setError(err.message))
      .finally(() => setLoading(false));
  }, [id]);

  if (loading) {
    return (
      <div className="min-h-[80vh] flex items-center justify-center">
        <div className="text-center">
          <div className="animate-spin text-4xl mb-4">⏳</div>
          <p className="text-gray-500">正在生成面试报告...</p>
        </div>
      </div>
    );
  }

  if (error || !report) {
    return (
      <div className="min-h-[80vh] flex items-center justify-center">
        <div className="text-center">
          <div className="text-4xl mb-4">📋</div>
          <p className="text-gray-500 mb-4">{error || '报告未找到'}</p>
          <Link to="/" className="text-blue-600 hover:underline">返回首页</Link>
        </div>
      </div>
    );
  }

  const radarData = {
    labels: ['技术能力', '编码能力', '系统设计', '沟通表达'],
    datasets: [{
      label: '面试评分',
      data: [
        report.tech_score || 0,
        report.coding_score || 0,
        report.design_score || 0,
        report.communication_score || 0,
      ],
      backgroundColor: 'rgba(59, 130, 246, 0.2)',
      borderColor: 'rgb(59, 130, 246)',
      borderWidth: 2,
      pointBackgroundColor: 'rgb(59, 130, 246)',
    }],
  };

  const radarOptions = {
    scales: {
      r: {
        beginAtZero: true,
        max: 10,
        ticks: { stepSize: 2 },
      },
    },
    plugins: {
      legend: { display: false },
    },
  };

  const getScoreColor = (score: number) => {
    if (score >= 8) return 'text-green-600 bg-green-50';
    if (score >= 6) return 'text-blue-600 bg-blue-50';
    if (score >= 4) return 'text-yellow-600 bg-yellow-50';
    return 'text-red-600 bg-red-50';
  };

  const getScoreLabel = (score: number) => {
    if (score >= 8) return '优秀';
    if (score >= 6) return '良好';
    if (score >= 4) return '一般';
    return '需提升';
  };

  let strengths: string[] = [];
  let improvements: string[] = [];
  try {
    strengths = JSON.parse(report.strengths || '[]');
    improvements = JSON.parse(report.improvements || '[]');
  } catch {}

  return (
    <div className="max-w-4xl mx-auto px-4 py-8">
      {/* Header */}
      <div className="text-center mb-8">
        <h1 className="text-3xl font-bold text-gray-800 mb-2">📊 面试报告</h1>
        <p className="text-gray-500">面试 #{id} · {report.created_at && new Date(report.created_at).toLocaleDateString('zh-CN')}</p>
      </div>

      {/* Overall Score */}
      <div className="bg-white rounded-2xl shadow-sm p-8 mb-6 text-center">
        <div className={`inline-flex items-center justify-center w-32 h-32 rounded-full ${getScoreColor(report.overall_score)} mb-4`}>
          <div>
            <div className="text-4xl font-extrabold">{report.overall_score?.toFixed(1)}</div>
            <div className="text-sm font-medium">{getScoreLabel(report.overall_score)}</div>
          </div>
        </div>
        <p className="text-gray-600 mt-4 max-w-lg mx-auto">{report.summary}</p>
      </div>

      {/* Radar Chart + Score Details */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6 mb-6">
        <div className="bg-white rounded-2xl shadow-sm p-6">
          <h3 className="text-lg font-semibold text-gray-800 mb-4">能力雷达图</h3>
          <div className="max-w-sm mx-auto">
            <Radar data={radarData} options={radarOptions} />
          </div>
        </div>

        <div className="bg-white rounded-2xl shadow-sm p-6">
          <h3 className="text-lg font-semibold text-gray-800 mb-4">分项评分</h3>
          <div className="space-y-4">
            {[
              { label: '技术能力', score: report.tech_score, icon: '🧠' },
              { label: '编码能力', score: report.coding_score, icon: '💻' },
              { label: '系统设计', score: report.design_score, icon: '🏗️' },
              { label: '沟通表达', score: report.communication_score, icon: '🗣️' },
            ].map((item, i) => (
              <div key={i}>
                <div className="flex justify-between items-center mb-1">
                  <span className="text-gray-700">{item.icon} {item.label}</span>
                  <span className={`px-2 py-0.5 rounded-full text-xs font-medium ${getScoreColor(item.score || 0)}`}>
                    {(item.score || 0).toFixed(1)} / 10
                  </span>
                </div>
                <div className="w-full bg-gray-100 rounded-full h-2.5">
                  <div
                    className={`h-2.5 rounded-full transition-all ${
                      (item.score || 0) >= 8 ? 'bg-green-500' : (item.score || 0) >= 6 ? 'bg-blue-500' : (item.score || 0) >= 4 ? 'bg-yellow-500' : 'bg-red-500'
                    }`}
                    style={{ width: `${(item.score || 0) * 10}%` }}
                  />
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* Strengths & Improvements */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6 mb-6">
        <div className="bg-white rounded-2xl shadow-sm p-6">
          <h3 className="text-lg font-semibold text-green-700 mb-4">✅ 优势</h3>
          <ul className="space-y-2">
            {strengths.map((s, i) => (
              <li key={i} className="flex items-start gap-2 text-gray-700">
                <span className="text-green-500 mt-0.5">•</span>
                <span>{s}</span>
              </li>
            ))}
          </ul>
        </div>
        <div className="bg-white rounded-2xl shadow-sm p-6">
          <h3 className="text-lg font-semibold text-orange-700 mb-4">📈 改进建议</h3>
          <ul className="space-y-2">
            {improvements.map((s, i) => (
              <li key={i} className="flex items-start gap-2 text-gray-700">
                <span className="text-orange-500 mt-0.5">•</span>
                <span>{s}</span>
              </li>
            ))}
          </ul>
        </div>
      </div>

      {/* Actions */}
      <div className="flex justify-center gap-4">
        <Link
          to="/"
          className="bg-gradient-to-r from-blue-500 to-purple-600 text-white px-8 py-3 rounded-xl font-medium hover:shadow-lg transition-all"
        >
          🔄 再来一次
        </Link>
        <Link
          to="/history"
          className="border border-gray-300 text-gray-700 px-8 py-3 rounded-xl font-medium hover:bg-gray-50 transition-all"
        >
          📋 查看历史
        </Link>
      </div>
    </div>
  );
}
