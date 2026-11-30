export interface TaskInfo {
  id: string
  name: string
  creator: string
  creator_role: number
  state: number
  status: string
  progress: number
  start_time: string | null
  end_time: string | null
  total_bytes: number
  error: string
  // optional fields for copy/move tasks (backend >= rename support)
  dst_name?: string
  src_path?: string
  dst_path?: string
  suggested_name?: string
}
