// Mengubah error dari Go menjadi teks tanpa prefix "Error:" yang berulang.
export function errText(err) {
  if (typeof err === 'string') return err
  if (err && err.message) return err.message
  return String(err)
}
