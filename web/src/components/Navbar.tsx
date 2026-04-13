import { Link, useNavigate } from 'react-router-dom';
import { useState, useEffect } from 'react';

export default function Navbar() {
  const navigate = useNavigate();
  const [user, setUser] = useState<{ id: number; username: string } | null>(null);
  const [menuOpen, setMenuOpen] = useState(false);

  useEffect(() => {
    const stored = localStorage.getItem('user');
    if (stored) {
      try { setUser(JSON.parse(stored)); } catch {}
    }
  }, []);

  const logout = () => {
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    setUser(null);
    navigate('/');
  };

  return (
    <nav className="bg-white shadow-sm border-b border-gray-200">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex justify-between h-16">
          <div className="flex items-center">
            <Link to="/" className="flex items-center gap-2">
              <div className="w-8 h-8 bg-gradient-to-br from-blue-500 to-purple-600 rounded-lg flex items-center justify-center">
                <span className="text-white font-bold text-sm">IP</span>
              </div>
              <span className="text-xl font-bold bg-gradient-to-r from-blue-600 to-purple-600 bg-clip-text text-transparent">
                InterviewPilot
              </span>
            </Link>
            <div className="hidden md:flex ml-10 space-x-4">
              <Link to="/" className="text-gray-600 hover:text-blue-600 px-3 py-2 text-sm font-medium transition-colors">
                首页
              </Link>
              {user && (
                <>
                  <Link to="/history" className="text-gray-600 hover:text-blue-600 px-3 py-2 text-sm font-medium transition-colors">
                    面试历史
                  </Link>
                  <Link to="/profile" className="text-gray-600 hover:text-blue-600 px-3 py-2 text-sm font-medium transition-colors">
                    个人中心
                  </Link>
                </>
              )}
            </div>
          </div>
          <div className="flex items-center gap-3">
            {user ? (
              <>
                <span className="text-sm text-gray-600 hidden sm:block">
                  👋 {user.username}
                </span>
                <button
                  onClick={logout}
                  className="text-sm text-gray-500 hover:text-red-500 transition-colors"
                >
                  退出
                </button>
              </>
            ) : (
              <>
                <Link to="/login" className="text-sm text-gray-600 hover:text-blue-600 transition-colors">
                  登录
                </Link>
                <Link
                  to="/register"
                  className="bg-gradient-to-r from-blue-500 to-purple-600 text-white px-4 py-2 rounded-lg text-sm font-medium hover:shadow-lg transition-all"
                >
                  免费注册
                </Link>
              </>
            )}
            <button className="md:hidden" onClick={() => setMenuOpen(!menuOpen)}>
              <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 6h16M4 12h16M4 18h16" />
              </svg>
            </button>
          </div>
        </div>
      </div>
      {menuOpen && (
        <div className="md:hidden border-t bg-white">
          <Link to="/" className="block px-4 py-2 text-gray-600" onClick={() => setMenuOpen(false)}>首页</Link>
          {user && (
            <>
              <Link to="/history" className="block px-4 py-2 text-gray-600" onClick={() => setMenuOpen(false)}>面试历史</Link>
              <Link to="/profile" className="block px-4 py-2 text-gray-600" onClick={() => setMenuOpen(false)}>个人中心</Link>
            </>
          )}
        </div>
      )}
    </nav>
  );
}
