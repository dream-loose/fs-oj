import { del, get, post, put } from './http'
import type {
  Contest,
  MyTeamAssignment,
  Problem,
  Team,
  TeamAssignmentDetail,
  TeamDetail,
  TestdataVersion,
  TestdataVersionDetail,
  TrainingList
} from '@/types'

// 团队空间：私有题目 / 私有题单 / 私有比赛都挂在 /teams/:id 下
export const teamApi = {
  /** 我加入的团队 */
  list: () => get<Team[]>('/teams'),
  create: (payload: { name: string; intro?: string; isPublic?: boolean }) => post<Team>('/teams', payload),
  join: (code: string) => post<Team>('/teams/join', { code }),
  detail: (id: number | string) => get<TeamDetail>(`/teams/${id}`),
  update: (id: number | string, payload: Record<string, any>) => put<Team>(`/teams/${id}`, payload),
  remove: (id: number | string) => del(`/teams/${id}`),
  leave: (id: number | string) => post(`/teams/${id}/leave`, {}),
  removeMember: (id: number | string, uid: number | string) => del(`/teams/${id}/members/${uid}`),
  setMemberRole: (id: number | string, uid: number | string, role: 'admin' | 'member') =>
    put(`/teams/${id}/members/${uid}`, { role }),
  assign: (
    id: number | string,
    payload: { trainingListId?: number; problemIds?: number[]; title?: string; dueAt?: string }
  ) => post(`/teams/${id}/assignments`, payload),
  removeAssignment: (id: number | string, aid: number | string) => del(`/teams/${id}/assignments/${aid}`),
  assignmentDetail: (id: number | string, aid: number | string) =>
    get<TeamAssignmentDetail>(`/teams/${id}/assignments/${aid}`),
  myAssignments: () => get<MyTeamAssignment[]>('/teams/mine/assignments'),

  /* ------------------------- 团队私有题目 ------------------------- */
  problems: (id: number | string) => get<Problem[]>(`/teams/${id}/problems`),
  createProblem: (id: number | string, payload: Record<string, any>) => post<Problem>(`/teams/${id}/problems`, payload),
  updateProblem: (id: number | string, pid: number | string, payload: Record<string, any>) =>
    put<Problem>(`/teams/${id}/problems/${pid}`, payload),
  deleteProblem: (id: number | string, pid: number | string) => del(`/teams/${id}/problems/${pid}`),
  copyProblem: (id: number | string, problemId: number) => post<Problem>(`/teams/${id}/problem-copy`, { problemId }),
  testdata: (id: number | string, pid: number | string) =>
    get<TestdataVersion[]>(`/teams/${id}/problems/${pid}/testdata`),
  testdataDetail: (id: number | string, pid: number | string, version: number) =>
    get<TestdataVersionDetail>(`/teams/${id}/problems/${pid}/testdata/${version}`),
  uploadTestdata: (id: number | string, pid: number | string, payload: Record<string, any>) =>
    post(`/teams/${id}/problems/${pid}/testdata`, payload),
  uploadChecker: (id: number | string, pid: number | string, payload: { source: string }) =>
    post(`/teams/${id}/problems/${pid}/checker`, payload),
  rejudgeProblem: (id: number | string, pid: number | string) => post(`/teams/${id}/problems/${pid}/rejudge`, {}),

  /* ------------------------- 团队私有题单 ------------------------- */
  training: (id: number | string) => get<TrainingList[]>(`/teams/${id}/training`),
  createTraining: (id: number | string, payload: { title: string; intro?: string; accent?: string; isPublic?: boolean }) =>
    post<TrainingList>(`/teams/${id}/training`, payload),
  updateTraining: (id: number | string, tid: number | string, payload: Record<string, any>) =>
    put<TrainingList>(`/teams/${id}/training/${tid}`, payload),
  deleteTraining: (id: number | string, tid: number | string) => del(`/teams/${id}/training/${tid}`),
  trainingItems: (id: number | string, tid: number | string, items: { problemId: number; note?: string }[]) =>
    put(`/teams/${id}/training/${tid}/items`, { items }),

  /* ------------------------- 团队私有比赛 ------------------------- */
  contests: (id: number | string) => get<Contest[]>(`/teams/${id}/contests`),
  createContest: (id: number | string, payload: Record<string, any>) => post<Contest>(`/teams/${id}/contests`, payload),
  updateContest: (id: number | string, cid: number | string, payload: Record<string, any>) =>
    put<Contest>(`/teams/${id}/contests/${cid}`, payload),
  deleteContest: (id: number | string, cid: number | string) => del(`/teams/${id}/contests/${cid}`)
}
