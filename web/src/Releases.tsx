import './releases.css'

// Business view of the app, for readers of Vietnamese. Update it with each feature.
const DONE = [
  ['Mời thành viên và đăng nhập', 'Chủ phòng tạo link mời dùng một lần. Người được mời tự đặt tài khoản.'],
  ['Kết nối Spotify', 'Chủ phòng kết nối một lần cho cả nhóm, dùng được 6 tháng. Thành viên không cần tài khoản Spotify.'],
  ['Chủ đề mỗi tuần', 'Chủ phòng mở tuần mới với tên chủ đề và mô tả.'],
  ['Tìm và chọn bài hát', 'Tìm bài trên Spotify rồi thêm vào tuần này. Ai chọn bài nào đều hiện tên.'],
  ['Phát nhạc', 'Bấm vào bài bất kỳ của tuần này để nghe. Hết bài, danh sách phát tiếp theo thứ tự được thêm vào.'],
  ['Xem lại các tuần trước', 'Danh sách bài của từng tuần được lưu lại.'],
  ['Xóa tuần', 'Chủ phòng có thể xóa hẳn một tuần cùng các bài hát, sau khi gõ chữ xác nhận.'],
]

// In the order they are planned.
const NEXT = [
  ['Chuyền quyền nghe', 'Mọi người thấy ai đang nghe. Muốn giành quyền nghe phải xác nhận trước.'],
  ['Bật và tắt jukebox', 'Chủ phòng có thể tạm khóa việc phát nhạc.'],
]

const LATER = ['Ảnh minh họa cho mỗi tuần', 'Đặt lại mật khẩu', 'Thêm chủ phòng mới']

/** Public: what works and what is coming. */
function Releases() {
  return (
    <main className="releases" lang="vi">
      <h1>Jukebox có gì?</h1>
      <p className="lead">Ứng dụng nghe nhạc chung cho buổi gặp hằng tuần của ban nhạc.</p>
      <p className="updated">Cập nhật ngày 28/12/2026</p>
      <div className="cols">
        <section>
          <h2>Đã dùng được</h2>
          <ul>
            {DONE.map(([name, about]) => (
              <li key={name}>
                <h3>{name}</h3>
                <p>{about}</p>
              </li>
            ))}
          </ul>
        </section>
        <section>
          <h2>Sắp có</h2>
          <ol className="next">
            {NEXT.map(([name, about], index) => (
              <li key={name}>
                <h3>
                  {name}
                  {index === 0 && <span className="tag">Tiếp theo</span>}
                </h3>
                <p>{about}</p>
              </li>
            ))}
          </ol>
          <h2>Dự kiến sau đó</h2>
          <ul>
            {LATER.map((name) => (
              <li key={name}>{name}</li>
            ))}
          </ul>
        </section>
      </div>
      <a href="/">← Quay lại jukebox</a>
    </main>
  )
}

export default Releases
