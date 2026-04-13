import { useEffect, useState } from 'react';
import { userAPI } from '../api';

export default function Profile() {
  const [profile, setProfile] = useState<any>(null);

  useEffect(() => {
    userAPI.getProfile().then(setProfile).catch(() => {});
  }, []);

  if (!profile) {
    return <div className="min-h-[80vh] flex items-center justify-center"><p className="text-gray-500">加载中...</p></div>;
  }

  return (
    <div className="max-w-2xl mx-auto px-4 py-8">
      <h1 className="text-2xl font-bold text-gray-800 mb-6">👤 个人中心</h1>

      <div className="bg-white rounded-2xl shadow-sm p-8">
        <div className="flex items-center gap-4 mb-6">
          <div className="w-16 h-16 bg-gradient-to-br from-blue-500 to-purple-600 rounded-full flex items-center justify-center">
            <span className="text-white text-2xl font-bold">
              {profile.user?.username?.charAt(0)?.toUpperCase() || '?'}
            </span>
          </div>
          <div>
            <h2 className="text-xl font-bold text-gray-800">{profile.user?.username}</h2>
            <p className="text-gray-500">{profile.user?.email}</p>
          </div>
        </div>

        <div className="grid grid-cols-2 gap-4">
          <div className="bg-blue-50 rounded-xl p-4 text-center">
            <div className="text-3xl font-bold text-blue-600">{profile.total_interviews || 0}</div>
            <div className="text-sm text-blue-500">面试次数</div>
          </div>
          <div className="bg-purple-50 rounded-xl p-4 text-center">
            <div className="text-3xl font-bold text-purple-600">
              {profile.user?.target_role || '未设置'}
            </div>
            <div className="text-sm text-purple-500">目标岗位</div>
          </div>
        </div>

        {profile.user?.bio && (
          <div className="mt-6 pt-6 border-t">
            <h3 className="text-sm font-semibold text-gray-500 mb-2">个人简介</h3>
            <p className="text-gray-700">{profile.user.bio}</p>
          </div>
        )}
      </div>
    </div>
  );
}
