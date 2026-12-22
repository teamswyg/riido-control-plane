// 이 파일은 tools/reactquerygen으로 생성됩니다. 직접 수정하지 마세요.
// 원본: contracts/ai-agent-client/control-plane-ai-agent-client.openapi.json

import type { QueryClient, UseMutationOptions, UseQueryOptions } from '@/lib/react-query';

/**
 * 같은 계정의 데스크톱 앱 마지막 접속 시각과 서버 응답 시각입니다. 웹 온보딩이 앱 연결을 확인할 때 씁니다.
 */
export interface AIAgentDesktopPresenceResponse {
  /**
   * 서버가 이 응답을 만든 시각입니다. 클라이언트는 브라우저 시계 대신 이 값으로 비교합니다.
   */
  checked_at: string;
  /**
   * 같은 계정이 데스크톱 앱에 마지막으로 접속한 서버 시각입니다. 접속 기록이 없으면 생략합니다.
   */
  last_seen_at?: string;
}

/**
 * RIID-5820 호스트 실행 환경과 검증 상태. 로컬 절대 경로·명령·credential은 포함하지 않는다. 누락은 legacy/unknown이며 검증 통과가 아니다.
 */
export interface AIAgentExecutionContext {
  diagnostic_code: "none" | "user_cancelled" | "run_cancelled" | "run_timeout" | "workspace_preparation_failed" | "session_scope_conflict" | "host_verification_failed" | "provider_blocked" | "provider_failed" | "process_aborted" | "unknown";
  next_action: "none" | "check_workspace" | "review_session" | "review_result" | "check_provider" | "review_permissions";
  verification_status: "not_configured" | "not_run" | "pending" | "passed" | "failed" | "cancelled" | "unknown";
  workspace_kind: "unknown" | "isolated" | "repository_clone" | "assignment_worktree" | "native_resume";
}

/**
 * 한 message에 같은 emoji로 남은 reaction 묶음입니다. 사람과 AI Agent reaction을 함께 셉니다.
 */
export interface AIAgentMessageReaction {
  /**
   * reaction을 남긴 순서대로 정렬합니다.
   */
  actors: AIAgentMessageReactionActor[];
  /**
   * actors 수와 같습니다.
   */
  count: number;
  /**
   * monolith 댓글 reaction과 같은 정규화 값입니다. 소문자 unified codepoint를 '-'로 이은 문자열이며 (예: 👀 1f440, ✅ 2705, ❌ 274c), 서버는 monolith reaction emoji catalog와 같은 규칙으로 정규화합니다.
   */
  emoji: string;
}

/**
 * reaction 하나를 남긴 사람 멤버 또는 AI Agent입니다.
 */
export interface AIAgentMessageReactionActor {
  /**
   * kind가 member이면 Riido user id, agent이면 agent_id입니다.
   */
  id: string;
  kind: AIAgentMessageReactionActorKind;
}

/**
 * task thread message reaction을 남긴 주체 종류입니다. 화면은 두 종류를 같은 reaction chip에 함께 셉니다.
 */
export type AIAgentMessageReactionActorKind = "member" | "agent";

/**
 * 온보딩 완료 문구의 언어입니다. 생략하면 ko를 사용합니다.
 */
export type AIAgentOnboardingLocale = "ko" | "en";

/**
 * 앱 온보딩 첫 작업 결과 템플릿 3종입니다. 결과 본문은 서버가 가진 승인된 문구를 사용합니다.
 */
export type AIAgentOnboardingTaskTemplateKey = "schedule" | "interview" | "launch";

/**
 * 현재 viewer가 확인할 수 있는 실행별 읽기 메타데이터입니다. 과거 본문·URL·요청자 정보는 반환하지 않습니다.
 */
export interface AIAgentRunRead {
  id?: string;
  kind: "task" | "project" | "milestone" | "parent_task" | "link" | "attachment" | "related_task" | "related_backlog" | "related_intake" | "related_meeting" | "comment" | "target" | "agent";
  /**
   * 조회 자료 화면 목록에 표시할지 여부입니다. 프롬프트로 제목·요약만 전달된 기록(via=prompt, part=title 또는 summary)은 false입니다.
   */
  listed: boolean;
  /**
   * 현재 조회자에게 보이는 자료와 기록된 조회 시점의 버전을 비교한 결과입니다. 수정이 확인되면 true, 비교 가능한 버전이 같으면 false이며, 부분 본문 등으로 비교할 수 없으면 생략합니다. 조회 시각만으로 수정 여부를 추정하지 않습니다.
   */
  modified_since_read?: boolean;
  /**
   * owner_kind가 가리키는 작업·미팅 ID입니다. `agent_directory`는 ID 없이 생략합니다.
   */
  owner_id?: string;
  /**
   * 링크·첨부·댓글·Agent 프로필이 속한 작업·미팅 종류입니다. Agent 프로필은 `agent_directory` 하나로 묶습니다. 기록 자체가 묶음 기준이면 생략합니다. 현재 조회자에게 보이는 자료로만 계산합니다.
   */
  owner_kind?: string;
  part: "body" | "summary" | "title" | "metadata" | "base" | "task" | "tree" | "resources" | "comments" | "profile";
  served_at: string;
  status: "served" | "truncated" | "denied" | "unavailable";
  /**
   * 현재 조회자의 권한으로 확인한 자료 제목입니다. 과거 스냅샷 제목은 사용하지 않으며, 현재 이름이 없으면 생략합니다.
   */
  title?: string;
  updated_at?: string;
  version?: string;
  via: "prompt" | "cli";
}

/**
 * AIAgentRunReadsResponse 타입입니다.
 */
export interface AIAgentRunReadsResponse {
  assignment_id: string;
  has_more: boolean;
  page: number;
  page_size: number;
  reads: AIAgentRunRead[];
  run_id: string;
  schema_version: string;
  /**
   * 현재 조회자에게 보이는 기록을 owner(없으면 기록 자체) 단위로 묶어, listed 기록이 하나 이상인 묶음 수입니다. 모든 페이지를 합한 값이며 숨긴 자료는 세지 않습니다.
   */
  source_total: number;
  task_id: string;
  thread_id: string;
}

/**
 * task thread action 요청 이후 client가 즉시 반영할 agent 작업 상태 응답입니다.
 */
export interface AIAgentTaskActionResponse {
  agent_id: string;
  agent_snapshot?: AIAgentTaskThreadAgentSnapshot;
  assignment_id?: string;
  assignment_state: AgentAssignmentState;
  comment_kind: AgentTaskCommentKind;
  confirmation_reason?: "answer_required" | "approval_required";
  execution_context?: AIAgentExecutionContext;
  failure_diagnostics?: AIAgentTaskThreadFailureDiagnostics;
  message: string;
  /**
   * completed/failed/cancelled 같은 terminal 상태에서만 채워지는 최종 결과 본문입니다. 진행 로그(lines)와 분리해 화면 결과 영역에 표시합니다.
   */
  result_message?: string;
  run_id: string;
  schema_version: string;
  task_id: string;
  thread_id: string;
  work_status: AgentWorkStatus;
}

/**
 * Click-time task body only. Does not save a document history version. Applied only after authorized workspace/task lookup; explicit empty content clears the body. Maximum 262144 UTF-8 bytes.
 */
export interface AIAgentTaskDocumentSnapshot {
  content: string;
  content_format: "html";
}

/**
 * 활성 thread filter들과 함께 사용하는 공통 client SSE stream handoff link입니다.
 */
export interface AIAgentTaskEventStreamLink {
  event_type: "agent_thread_progress";
  href: string;
  rel: "agent_thread_progress_stream";
}

/**
 * AI Agent task thread가 생성될 때 캡처한 agent 표시/권한 snapshot입니다. live agent가 삭제되거나 수정되어도 과거 thread read-model을 안정적으로 렌더링하기 위해 사용합니다.
 */
export interface AIAgentTaskThreadAgentSnapshot {
  agent_id: string;
  captured_at?: string;
  model_id?: string;
  model_label?: string;
  name?: string;
  owner_principal_id?: string;
  /**
   * thread snapshot 시점의 profile 색상입니다.
   */
  profile_color?: AgentProfileColor;
  profile_thumbnail_url?: string;
  runtime_kind?: RuntimeKind;
  tmp_color?: string;
  visibility?: AgentVisibility;
  workspace_id?: string;
}

/**
 * task 화면 진입 시 먼저 읽는 AI Agent thread cold collection 응답입니다.
 */
export interface AIAgentTaskThreadCollectionResponse {
  active_stream?: AIAgentTaskThreadStreamLink;
  assigned_agent_ids: string[];
  schema_version: string;
  task_id: string;
  threads: AIAgentTaskThreadRecord[];
}

/**
 * terminal failure thread에만 붙는 서버 투영 진단입니다. assignment event metadata의 result/failure 분류를 클라이언트가 문자열 파싱 없이 표시하거나 필터링할 수 있게 합니다.
 */
export interface AIAgentTaskThreadFailureDiagnostics {
  /**
   * control-plane/daemon 공통 failure category입니다. 예: provider_blocked, provider_timeout, process_aborted, provider_result_failed.
   */
  failure_category?: string;
  /**
   * 사용자에게 노출 가능한 실패 요약입니다. 로컬 파일 경로나 riido_log transport payload는 포함하지 않습니다.
   */
  message?: string;
  /**
   * daemon/provider terminal result status입니다. 예: failed, blocked, timeout, aborted.
   */
  result_status?: string;
}

/**
 * v3 task 화면 진입 시 thread별 user/agent/progress history와 deduplicated agent snapshot map을 함께 읽는 응답입니다.
 */
export interface AIAgentTaskThreadHistoryCollectionResponse {
  active_stream?: AIAgentTaskThreadStreamLink;
  /**
   * agent_snapshot_id를 key로 하는 snapshot map입니다. thread row는 이 map을 참조하여 snapshot 중복 전송을 줄입니다.
   */
  agent_snapshots?: Record<string, AIAgentTaskThreadAgentSnapshot>;
  assigned_agent_ids: string[];
  schema_version: string;
  task_id: string;
  threads: AIAgentTaskThreadHistoryRecord[];
}

/**
 * v3 task thread history에서 사용자 지시, agent 결과, runtime progress를 한 timeline 안에 보존하는 message row입니다.
 */
export interface AIAgentTaskThreadHistoryMessage {
  assignment_id?: string;
  body?: string;
  comment_kind?: AgentTaskCommentKind;
  /**
   * Optional server-projected user-facing progress summary, shared by live SSE and cold history. At most 180 Unicode characters of plain single-line text from known tool.collecting/tool.running description or tool.completed summary arguments only; omit for unknown/internal progress and assistant partials. This field is display copy, never an execution or authorization signal.
   */
  display_message?: string;
  message_id: string;
  observed_at?: string;
  /**
   * role이 user 또는 agent인 message에 남은 reaction 목록입니다. reaction이 없으면 생략하고, progress message에는 생기지 않습니다.
   */
  reactions?: AIAgentMessageReaction[];
  result_message?: string;
  role: AIAgentTaskThreadMessageRole;
  run_id?: string;
  seq?: number;
  source_message_id?: string;
}

/**
 * v3 task 화면에서 한 AI Agent thread를 historical message timeline으로 복원하기 위한 record입니다.
 */
export interface AIAgentTaskThreadHistoryRecord {
  active_stream?: AIAgentTaskThreadStreamLink;
  agent_id: string;
  /**
   * agent_snapshots map에서 표시 snapshot을 찾기 위한 key입니다.
   */
  agent_snapshot_id?: string;
  assignment_id?: string;
  assignment_state: AgentAssignmentState;
  completed_at?: string;
  /**
   * assignment_state=waiting_for_user인 실행이 답변(answer_required)과 승인(approval_required) 중 무엇을 기다리는지입니다. 기다리는 상태가 아니면 생략합니다.
   */
  confirmation_reason?: "answer_required" | "approval_required";
  /**
   * 같은 AI Agent 댓글 카드 안에서 이어지는 reply chain을 묶는 stable key입니다. 새 배정은 새 conversation_id를 만들고, 기존 thread 답글은 기존 conversation_id를 상속합니다.
   */
  conversation_id: string;
  execution_context?: AIAgentExecutionContext;
  failure_diagnostics?: AIAgentTaskThreadFailureDiagnostics;
  messages: AIAgentTaskThreadHistoryMessage[];
  /**
   * 후속 답글 실행이면 사용자가 답글을 단 원본/직전 thread_id입니다. 새 배정이면 생략합니다.
   */
  parent_thread_id?: string;
  /**
   * 이 실행을 시작한 사용자 principal_id입니다. 배정·댓글 멘션·답글 재실행 시점에 기록하며, 이후 재개·중지·해제로 바뀌지 않습니다. 기록 이전 실행과 runtime 이벤트만으로 생긴 실행은 생략합니다.
   */
  requested_by?: string;
  run_id: string;
  started_at?: string;
  task_id: string;
  thread_id: string;
  work_status: AgentWorkStatus;
}

/**
 * reaction 변경 뒤 대상 message의 전체 reaction 목록입니다. client는 이 응답으로 해당 message의 reaction chip을 바로 갱신합니다.
 */
export interface AIAgentTaskThreadMessageReactionsResponse {
  message_id: string;
  reactions: AIAgentMessageReaction[];
  thread_id: string;
}

/**
 * v3 task thread history에서 한 message row의 작성 주체 또는 진행 로그 역할입니다.
 */
export type AIAgentTaskThreadMessageRole = "user" | "agent" | "progress";

/**
 * task 화면에 표시할 AI Agent thread의 cold record입니다.
 */
export interface AIAgentTaskThreadRecord {
  agent_id: string;
  agent_snapshot?: AIAgentTaskThreadAgentSnapshot;
  assignment_id?: string;
  assignment_state: AgentAssignmentState;
  comment_kind: AgentTaskCommentKind;
  completed_at?: string;
  confirmation_reason?: "answer_required" | "approval_required";
  execution_context?: AIAgentExecutionContext;
  failure_diagnostics?: AIAgentTaskThreadFailureDiagnostics;
  lines: AgentThreadProgressLine[];
  message: string;
  /**
   * completed/failed/cancelled 같은 terminal 상태에서만 채워지는 최종 결과 본문입니다. lines에는 진행 로그만 유지합니다.
   */
  result_message?: string;
  run_id: string;
  source_comment_id?: string;
  source_message_id?: string;
  started_at?: string;
  task_id: string;
  thread_id: string;
  work_status: AgentWorkStatus;
}

/**
 * 활성 task thread가 있을 때 client가 연결할 SSE stream handoff link입니다.
 */
export interface AIAgentTaskThreadStreamLink {
  event_type: "agent_thread_progress";
  href: string;
  rel: "agent_thread_progress_stream";
  run_id: string;
  task_id: string;
  thread_id: string;
}

/**
 * task 내 여러 active AI Agent thread를 하나의 SSE stream으로 구독하기 위한 handoff 응답입니다.
 */
export interface AIAgentTaskThreadStreamSubscriptionResponse {
  active_thread_filters: AIAgentTaskThreadStreamTarget[];
  schema_version: string;
  stream: AIAgentTaskEventStreamLink;
  task_id: string;
}

/**
 * 공통 SSE stream에서 client가 적용할 활성 task thread filter입니다.
 */
export interface AIAgentTaskThreadStreamTarget {
  agent_id: string;
  run_id: string;
  thread_id: string;
}

/**
 * 사람 멤버가 task thread message에 emoji reaction을 남기는 요청입니다. AI Agent reaction은 이 요청으로 만들 수 없습니다.
 */
export interface AddAIAgentTaskThreadMessageReactionRequest {
  /**
   * monolith 댓글 reaction과 같은 정규화 값입니다. 소문자 unified codepoint를 '-'로 이은 문자열이며 (예: 👀 1f440, ✅ 2705, ❌ 274c), 서버는 monolith reaction emoji catalog와 같은 규칙으로 정규화합니다.
   */
  emoji: string;
}

/**
 * agent 삭제와 runtime lifecycle에 의해 변경되는 task assignment 상태입니다.
 */
export type AgentAssignmentState = "queued" | "running" | "stopping" | "stopped" | "completed" | "failed" | "unassigned";

/**
 * task 참여자 드롭다운에서 표시할 agent 목록 응답입니다. bootstrap.agents[]와 달리 task_id 기준 권한/상태를 반영합니다.
 */
export interface AgentClientListResponse {
  /**
   * 현재 task/subtask 참여자 드롭다운에서 배정 가능한 agent 목록입니다. 여기의 agent_id를 tasks.assign mutation에 전달합니다.
   */
  agents: AgentClientRecord[];
  schema_version: string;
}

/**
 * v2 task 참여자 드롭다운에서 표시할 workspace-scoped agent 목록 응답입니다. v2.aiAgent.bootstrap.agents[]와 달리 workspace_id와 task_id 기준 권한/상태를 반영합니다.
 */
export interface AgentClientListResponseV2 {
  /**
   * 현재 workspace의 task/subtask 참여자 드롭다운에서 배정 가능한 agent 목록입니다. 여기의 agent_id를 v2.aiAgent.tasks.assign mutation에 전달합니다.
   */
  agents: AgentClientRecordV2[];
  schema_version: string;
}

/**
 * client 설정/목록/배정 화면에 전달되는 agent 요약 record입니다. agent_id는 bootstrap.agents[]와 tasks.assignableAgents.agents[]에서 client가 mutation에 넘기는 안정 식별자입니다.
 */
export interface AgentClientRecord {
  /**
   * client가 agent 상세/수정/삭제/배정 mutation에 전달하는 안정 식별자입니다. 설정/목록 화면에서는 bootstrap.agents[]에서 얻고, task 참여자 드롭다운에서는 tasks.assignableAgents.agents[]에서 얻습니다.
   */
  agent_id: string;
  assigned_task_count: number;
  created_at: string;
  description?: string;
  editability: AgentEditability;
  instruction?: string;
  is_owned_by_viewer: boolean;
  model_id?: string;
  model_label?: string;
  name: string;
  owner_principal_id: string;
  /**
   * agent profile 색상입니다. 생성 시 정해지며 이후 설정 수정 요청으로 바뀌지 않습니다.
   */
  profile_color?: AgentProfileColor;
  profile_thumbnail_url?: string;
  reference_folders?: AgentReferenceFolders;
  runtime_id?: string;
  runtime_kind?: RuntimeKind;
  /**
   * fixture-created agent에 복사되는 avatar fallback color입니다. 예: #C9A452. 직접 설정 agent는 생략될 수 있습니다.
   */
  tmp_color?: string;
  updated_at: string;
  visibility: AgentVisibility;
  work_status: AgentWorkStatus;
}

/**
 * 단일 agent 변경 후 최신 agent record를 반환하는 응답입니다.
 */
export interface AgentClientRecordResponse {
  agent: AgentClientRecord;
  schema_version: string;
}

/**
 * v2 단일 agent 변경 후 최신 workspace-scoped agent record를 반환하는 응답입니다.
 */
export interface AgentClientRecordResponseV2 {
  agent: AgentClientRecordV2;
  schema_version: string;
}

/**
 * v2 client 설정/목록/배정 화면에 전달되는 workspace-scoped agent 요약 record입니다. agent_id는 v2.aiAgent.bootstrap.agents[]와 v2.aiAgent.tasks.assignableAgents.agents[]에서 client가 mutation에 넘기는 안정 식별자입니다.
 */
export interface AgentClientRecordV2 {
  /**
   * client가 workspace-scoped agent 상세/수정/삭제/배정 mutation에 전달하는 안정 식별자입니다. 설정/목록 화면에서는 v2.aiAgent.bootstrap.agents[]에서 얻고, task 참여자 드롭다운에서는 v2.aiAgent.tasks.assignableAgents.agents[]에서 얻습니다.
   */
  agent_id: string;
  assigned_task_count: number;
  created_at: string;
  description?: string;
  editability: AgentEditability;
  instruction?: string;
  is_owned_by_viewer: boolean;
  model_id?: string;
  model_label?: string;
  name: string;
  owner_principal_id: string;
  /**
   * agent profile 색상입니다. 생성 시 정해지며 이후 설정 수정 요청으로 바뀌지 않습니다.
   */
  profile_color: AgentProfileColor;
  profile_thumbnail_url?: string;
  reference_folders?: AgentReferenceFolders;
  runtime_id?: string;
  runtime_kind?: RuntimeKind;
  /**
   * fixture-created agent에 복사되는 avatar fallback color입니다. 예: #C9A452. 직접 설정 agent는 생략될 수 있습니다.
   */
  tmp_color?: string;
  updated_at: string;
  visibility: AgentVisibility;
  work_status: AgentWorkStatus;
  /**
   * agent가 소속된 workspace id입니다. v2에서는 URL path의 workspace_id로 서버가 stamp합니다.
   */
  workspace_id: string;
}

/**
 * 실행 중 에이전트가 읽은 자료를 client SSE로 전달하는 event입니다. 프롬프트로 넘긴 자료(via=prompt)는 실행 시작 때 한 번, 에이전트가 직접 조회한 자료(via=cli)는 조회할 때마다 전달됩니다.
 */
export interface AgentContextReadEvent {
  agent_id: string;
  assignment_id: string;
  event_type: "agent_context_read";
  omitted_sources?: number;
  run_id: string;
  schema_version: string;
  served_at: string;
  sources: AgentContextReadSource[];
  task_id: string;
  thread_id: string;
  trigger_kind?: "assign" | "thread_message" | "comment";
  via: "prompt" | "cli";
}

/**
 * 에이전트가 이번 실행에서 읽은 Riido 자료 한 건입니다. 본문 내용, URL, 토큰은 담지 않습니다.
 */
export interface AgentContextReadSource {
  id?: string;
  kind: "task" | "project" | "milestone" | "parent_task" | "link" | "attachment" | "related_task" | "related_backlog" | "related_intake" | "related_meeting" | "comment" | "target" | "agent";
  part: "body" | "summary" | "title" | "metadata" | "base" | "task" | "tree" | "resources" | "comments" | "profile";
  status: "served" | "truncated" | "denied" | "unavailable";
  updated_at?: string;
  version?: string;
}

/**
 * AgentDashboardDay 타입입니다.
 */
export interface AgentDashboardDay {
  completed: number;
  date: string;
}

/**
 * AgentDashboardResponse 타입입니다.
 */
export interface AgentDashboardResponse {
  active_days: number;
  activity: AgentDashboardDay[];
  activity_completed: number;
  activity_end: string;
  activity_start: string;
  agent_id: string;
  completed_runs: number;
  confirmation_count: number;
  current?: AgentDashboardTask;
  has_next_page: boolean;
  history: AgentDashboardTask[];
  history_durable: boolean;
  observed_since?: string;
  page: number;
  page_size: number;
  queue: AgentDashboardTask[];
  schema_version: string;
  scope: string;
  time_zone: string;
  total: number;
  waiting_count: number;
  work_status: string;
}

/**
 * AgentDashboardTask 타입입니다.
 */
export interface AgentDashboardTask {
  agent_id: string;
  assignment_id: string;
  confirmation_reason?: string;
  created_by?: string;
  duration_seconds?: number;
  ended_at?: string;
  key_number: string;
  message: string;
  queue_position: number;
  queued_at: string;
  run_id: string;
  started_at?: string;
  state: string;
  task_id: string;
  title: string;
}

/**
 * agent를 현재 수정할 수 있는지 나타냅니다.
 */
export type AgentEditability = "editable" | "blocked_assigned_tasks";

/**
 * agent 수정 가능 여부 변경을 전달하는 SSE event입니다.
 */
export interface AgentEditabilityChangedEvent {
  agent_id: string;
  assigned_task_count?: number;
  editability: AgentEditability;
  event_type: "agent_editability_changed";
  schema_version: string;
}

/**
 * agent 수정 가능 여부와 차단 사유를 알려주는 응답입니다.
 */
export interface AgentEditabilityResponse {
  agent_id: string;
  assigned_task_count: number;
  editability: AgentEditability;
  reason?: string;
  schema_version: string;
}

/**
 * AI Agent 온보딩에서 선택할 수 있는 서버 제공 fixture입니다. 템플릿 엔티티가 아니라 agent 생성 폼에 복사할 고정 초기값입니다.
 */
export interface AgentOnboardingFixture {
  /**
   * fixture 선택 시 생성 폼에 미리 채울 공개 범위입니다. 기본값은 안전하게 private 값을 사용합니다.
   */
  default_visibility: AgentVisibility;
  /**
   * 에이전트 설명 기본값입니다. 최대 160자입니다.
   */
  description: string;
  /**
   * fixture를 안정적으로 구분하는 ID입니다. 직접 설정 행은 포함되지 않습니다.
   */
  fixture_id: string;
  /**
   * 에이전트 지침 기본값입니다. 최대 1000자입니다.
   */
  instruction: string;
  /**
   * 에이전트 생성 폼에 복사할 기본 이름입니다.
   */
  name: string;
  /**
   * 에이전트 프로필 이미지로 복사할 HTTPS 썸네일 URL입니다.
   */
  profile_thumbnail_url?: string;
  /**
   * fixture에 권장하는 런타임 종류입니다. 선택 가능 여부는 devices.runtimes로 다시 판단합니다.
   */
  recommended_runtime_kind?: RuntimeKind;
  /**
   * fixture 목록에 보조로 표시할 역할 라벨입니다.
   */
  role_label?: string;
  /**
   * 피그마 온보딩 avatar swatch에서 온 fixture fallback color입니다. 생성된 agent에는 표시 보조값으로 복사될 수 있습니다.
   */
  tmp_color?: string;
}

/**
 * 온보딩 화면에서 사용할 서버 제공 fixture 목록 응답입니다. 직접 설정은 포함하지 않습니다.
 */
export interface AgentOnboardingFixtureListResponse {
  fixtures: AgentOnboardingFixture[];
  schema_version: string;
}

/**
 * AI Agent profile 색상 4종입니다.
 */
export type AgentProfileColor = "blue" | "orange" | "green" | "purple";

/**
 * 브라우저가 S3 POST upload form에 그대로 포함해야 하는 name/value field입니다.
 */
export interface AgentProfileThumbnailUploadFormField {
  name: string;
  value: string;
}

/**
 * agent 프로필 썸네일 S3 POST upload intent입니다. 클라이언트는 form_fields와 file field를 upload_url로 전송하고, 저장 요청에는 profile_thumbnail_url만 전달합니다.
 */
export interface AgentProfileThumbnailUploadResponse {
  expires_at: string;
  form_fields: AgentProfileThumbnailUploadFormField[];
  /**
   * 파일 binary를 담을 multipart field name입니다. 현재 file입니다.
   */
  form_file_field: string;
  max_content_length_bytes: number;
  /**
   * S3 upload에 사용할 HTTP method입니다. 현재 POST입니다.
   */
  method: string;
  /**
   * 업로드 성공 후 agent create/update 요청의 profile_thumbnail_url에 저장할 CDN URL입니다.
   */
  profile_thumbnail_url: string;
  schema_version: string;
  /**
   * 브라우저가 multipart/form-data POST를 보낼 S3 endpoint입니다.
   */
  upload_url: string;
}

/**
 * Local reference paths bound to one device and runtime. Does not change cwd.
 */
export interface AgentReferenceFolders {
  device_id: string;
  paths: string[];
  runtime_id: string;
}

/**
 * Opaque semantic cursors for committed read projections; timestamps and progress do not force history reads.
 */
export interface AgentSnapshotSyncCursors {
  bootstrap: string;
  membership: string;
  presence: string;
  threads: string;
}

/**
 * Negotiated sync=1 only. Every connection starts with reset=true and a fresh client snapshot confirmation; never disable polling merely because SSE opened. Five-second heartbeats carry committed semantic cursors. Changed cursors refresh only affected projections; missed heartbeat, failed reads, auth/overflow/connection errors restore fallback polling. Older servers omit this event. Runtime polling may stop only while presence_reliable=true, after identity-fenced shared heartbeat observations are confirmed; absence, expiry, read errors, credential rotation and old servers keep the runtime fallback.
 */
export interface AgentSnapshotSyncEvent {
  cursors: AgentSnapshotSyncCursors;
  event_type: "agent_snapshot_sync";
  presence_reliable?: boolean;
  protocol: "committed-v1";
  reset: boolean;
  workspace_id: string;
}

/**
 * task thread에 기록되는 AI Agent 상태 update 종류입니다. 기존 comment 필드명은 호환명입니다.
 */
export type AgentTaskCommentKind = "queued_by_busy_agent" | "assignment_started" | "stopped_by_agent_deleted" | "stopped_by_user_request" | "runtime_progress" | "task_completed" | "task_failed";

/**
 * 배정자에게 전달하는 실행 결과·확인 요청. 업무 완료와 구분하고 신규 연결에는 과거 알림을 재생하지 않는다.
 */
export interface AgentTaskNotificationEvent {
  agent_id: string;
  assignment_id: string;
  assignment_state: AgentAssignmentState;
  confirmation_reason?: "answer_required" | "approval_required";
  created_by: string;
  event_id: string;
  event_type: "agent_task_notification";
  notification_type: "started" | "result_ready" | "answer_required" | "approval_required" | "failed";
  occurred_at: string;
  recipient_principal_id: string;
  run_id: string;
  schema_version: string;
  task_id: string;
  team_id?: string;
  work_status: AgentWorkStatus;
  workspace_id: string;
}

/**
 * 활성 task thread에 추가된 AI Agent 진행 상태를 client SSE로 전달하는 event입니다.
 */
export interface AgentThreadProgressEvent {
  agent_id: string;
  assignment_id?: string;
  assignment_state: AgentAssignmentState;
  batch_ended_at?: string;
  batch_started_at?: string;
  comment_kind: AgentTaskCommentKind;
  event_type: "agent_thread_progress";
  lines: AgentThreadProgressLine[];
  run_id: string;
  schema_version: string;
  task_id: string;
  thread_id: string;
  work_status: AgentWorkStatus;
}

/**
 * daemon이 batch로 보고한 runtime 진행 메시지 한 줄입니다.
 */
export interface AgentThreadProgressLine {
  /**
   * Optional server-projected user-facing progress summary, shared by live SSE and cold history. At most 180 Unicode characters of plain single-line text from known tool.collecting/tool.running description or tool.completed summary arguments only; omit for unknown/internal progress and assistant partials. This field is display copy, never an execution or authorization signal.
   */
  display_message?: string;
  message: string;
  message_key?: string;
  observed_at?: string;
  seq: number;
}

/**
 * agent의 workspace 공개 범위입니다.
 */
export type AgentVisibility = "public" | "private";

/**
 * runtime output과 task assignment state에서 파생된 client 표시용 agent 작업 상태입니다.
 */
export type AgentWorkStatus = "idle" | "queued" | "running" | "waiting_for_user" | "completed" | "failed" | "offline";

/**
 * agent 작업 상태와 task thread 상태 변경을 전달하는 SSE event입니다.
 */
export interface AgentWorkStatusChangedEvent {
  agent_id: string;
  assignment_id?: string;
  assignment_state?: AgentAssignmentState;
  comment_kind?: AgentTaskCommentKind;
  confirmation_reason?: "answer_required" | "approval_required";
  event_type: "agent_work_status_changed";
  execution_context?: AIAgentExecutionContext;
  failure_diagnostics?: AIAgentTaskThreadFailureDiagnostics;
  /**
   * terminal 작업 상태 변경 시 전달되는 최종 결과 본문입니다. 진행 로그 SSE와 분리해 결과 영역 갱신에 사용합니다.
   */
  result_message?: string;
  run_id?: string;
  schema_version: string;
  task_id?: string;
  thread_id?: string;
  work_status: AgentWorkStatus;
}

/**
 * 작업 배정 요청. recovery_policy는 실행 전 검증에 한정된 유한 복구 예산이며 명시적 fallback은 서버가 같은 소유자의 같은 device/model inventory 및 권한을 검증한 경우에만 허용한다.
 */
export interface AssignAIAgentTaskRequest {
  agent_id: string;
  document_snapshot?: AIAgentTaskDocumentSnapshot;
  instruction?: string;
  recovery_policy?: ProviderRecoveryPolicy;
  request_id?: string;
}

/**
 * workspace task/card 목록에서 현재 배정된 AI Agent를 표시하기 위한 최소 profile 값입니다.
 */
export interface AssignedAgentProfile {
  /**
   * agent profile_thumbnail_url에서 파생된 표시용 이미지 URL입니다.
   */
  avatar_url?: string;
  /**
   * 배정된 Agent의 고정 profile 색상입니다. tmp_color와 독립적으로 항상 내려갑니다.
   */
  profile_color: AgentProfileColor;
  /**
   * fixture-created agent에 복사된 avatar fallback color입니다. 예: 리도 #C9A452.
   */
  tmp_color?: string;
}

/**
 * workspace 안에서 현재 AI Agent가 배정된 task/subtask component_id를 key로 하는 profile 표시용 해시맵 응답입니다.
 */
export interface AssignedAgentProfileMapResponse {
  /**
   * 실제 Riido component_id/task_id 문자열을 key로 사용합니다. 예: {"23958923859":{"avatar_url":"https://...","tmp_color":"#C9A452"}}
   */
  assigned_agent_profiles: Record<string, AssignedAgentProfile>;
  schema_version: string;
  /**
   * Task ID keyed persistent Agent membership collections. Includes completed and stopped Agents until explicit participant removal. The legacy assigned_agent_profiles field remains active-only.
   */
  task_agent_participants?: Record<string, TaskAgentParticipantCollection>;
  workspace_id: string;
}

/**
 * AI Agent 설정/온보딩 화면 진입 시 필요한 agent와 device runtime 초기 데이터입니다. agents[]는 settings/list 화면의 agent list이자 agent_id 출처입니다.
 */
export interface ClientBootstrapResponse {
  /**
   * AI Agent 설정/목록 화면에서 출력할 visible agent 배열입니다. 이 배열의 agent_id는 agent 수정/삭제/daemon 상세 조회 같은 settings/list action의 입력으로 사용합니다. task 참여자 드롭다운에서 배정할 agent_id는 tasks.assignableAgents.agents[]를 우선 사용합니다.
   */
  agents: AgentClientRecord[];
  client_kind: ClientKind;
  devices: DeviceRecord[];
  schema_version: string;
  workspace_id: string;
}

/**
 * v2 AI Agent 설정/온보딩 화면 진입 시 선택된 workspace의 agent와 account-owned device runtime 초기 데이터입니다. agents[]는 settings/list 화면의 workspace-visible agent list이자 agent_id 출처입니다.
 */
export interface ClientBootstrapResponseV2 {
  /**
   * 선택된 workspace의 AI Agent 설정/목록 화면에서 출력할 visible agent 배열입니다. 이 배열의 agent_id는 agent 수정/삭제/daemon 상세 조회 같은 settings/list action의 입력으로 사용합니다. task 참여자 드롭다운에서 배정할 agent_id는 v2.aiAgent.tasks.assignableAgents.agents[]를 우선 사용합니다.
   */
  agents: AgentClientRecordV2[];
  client_kind: ClientKind;
  devices: DeviceRecord[];
  schema_version: string;
  workspace_id: string;
}

/**
 * AI Agent control-plane surface를 소비하는 client 종류입니다.
 */
export type ClientKind = "web" | "desktop_webview";

/**
 * web과 desktop webview client가 소비하는 SSE event union입니다.
 */
export type ClientStreamEvent = DeviceRuntimeSnapshotEvent | DeviceDaemonStatusEvent | AgentEditabilityChangedEvent | AgentWorkStatusChangedEvent | AgentThreadProgressEvent | AgentTaskNotificationEvent | AgentContextReadEvent | AgentSnapshotSyncEvent;

/**
 * 앱 온보딩의 첫 작업 결과를 workspace task에 기록하는 요청입니다. 서버는 실행 큐에 배정을 만들지 않고, agent를 task 참여자로 추가한 뒤 agent가 남긴 완료 댓글 한 건을 기록합니다.
 */
export interface CompleteAIAgentOnboardingTaskRequest {
  /**
   * 온보딩으로 깨운 agent의 안정 식별자입니다.
   */
  agent_id: string;
  /**
   * 완료 문구 언어입니다. 생략하면 ko입니다.
   */
  locale?: AIAgentOnboardingLocale;
  /**
   * 같은 완료 요청을 다시 보낼 때 쓰는 idempotency key입니다. 같은 값이면 기존 결과를 돌려줍니다.
   */
  request_id?: string;
  /**
   * 완료 결과 템플릿입니다.
   */
  template_key: AIAgentOnboardingTaskTemplateKey;
}

/**
 * agent 권한으로 접근 가능한 daemon start/restart/stop command 요청입니다. reason은 audit 표시용이며 화면 표시 정책은 client가 결정합니다.
 */
export interface ControlDeviceDaemonRequest {
  reason?: string;
}

/**
 * task thread에 사용자의 다음 작업 지시 메시지를 남기는 정식 요청입니다. thread_id가 target agent를 결정하므로 agent_id를 받지 않습니다.
 */
export interface CreateAIAgentTaskThreadMessageRequest {
  body: string;
  document_snapshot?: AIAgentTaskDocumentSnapshot;
  /**
   * Stable execution identity scoped to task, agent, authorized principal and workspace. Retry the same request with the same body and document snapshot; the first committed execution wins.
   */
  request_id?: string;
  source_message_id?: string;
}

/**
 * Figma agent 추가/설정 화면의 저장 요청입니다. 프로필 사진은 profile_thumbnail_url 문자열로 받으며, 이미지 파일은 createAIAgentProfileThumbnailUpload가 발급한 업로드 intent로 먼저 전송합니다. 이름(name), 설명(description), 런타임(runtime_id), 모델(model_id), 공개 범위(visibility), 지침(instruction)을 같은 agent 설정으로 저장합니다.
 */
export interface CreateAgentConfigurationRequest {
  /**
   * agent 추가 화면의 설명 입력값입니다.
   */
  description?: string;
  /**
   * agent 추가 화면의 지침 textarea 입력값입니다.
   */
  instruction?: string;
  /**
   * 선택 runtime의 RuntimeRecord.models[]에서 고르는 모델 dropdown 선택값입니다. 생략하면 runtime 기본 모델로 저장됩니다.
   */
  model_id?: string;
  /**
   * agent 추가 화면의 이름 입력값입니다.
   */
  name: string;
  /**
   * 생성 화면에서 미리 선택한 기본 프로필 그라데이션 색상입니다. 유효한 값을 보내면 그대로 저장하고, 생략하면 서버가 워크스페이스에서 가장 적게 사용한 색상 중 하나를 선택합니다. 생성 후에는 변경되지 않습니다.
   */
  profile_color?: AgentProfileColor;
  /**
   * agent 프로필 사진 URL입니다. createAIAgentProfileThumbnailUpload 응답의 profile_thumbnail_url 값을 저장합니다.
   */
  profile_thumbnail_url?: string;
  reference_folders?: AgentReferenceFolders;
  /**
   * agent가 사용할 런타임 dropdown 선택값입니다.
   */
  runtime_id: string;
  /**
   * agent 공개 범위 radio 입력값입니다.
   */
  visibility: AgentVisibility;
}

/**
 * agent 프로필 썸네일 파일을 기존 CDN/S3 media path로 업로드하기 위한 one-time upload intent 요청입니다.
 */
export interface CreateAgentProfileThumbnailUploadRequest {
  /**
   * 업로드할 파일 크기입니다. 서버가 허용 범위를 S3 POST policy에 고정합니다.
   */
  content_length_bytes: number;
  /**
   * 업로드할 이미지 MIME type입니다. 지원 값은 image/png, image/jpeg, image/webp입니다.
   */
  content_type: string;
  /**
   * 클라이언트가 선택한 원본 파일명입니다. object key나 public URL에는 사용하지 않습니다.
   */
  file_name?: string;
}

/**
 * Fixture 전용 agent 생성 요청입니다. 기존 agent 설정 7개 필드를 그대로 사용하고, 응답 유실에 대비한 optional request_id만 추가합니다. 같은 소유자·workspace·operation 범위에서 같은 request_id와 전체 payload/fixture를 서버의 최초 생성 시도 timestamp부터 24시간 동안 재전송하면 같은 agent_id를 HTTP 201로 반환합니다. 일반 생성 요청에는 request_id를 추가하지 않습니다.
 */
export interface CreateOnboardingAgentRequest {
  /**
   * agent 추가 화면의 설명 입력값입니다.
   */
  description?: string;
  /**
   * agent 추가 화면의 지침 textarea 입력값입니다.
   */
  instruction?: string;
  /**
   * 선택 runtime의 RuntimeRecord.models[]에서 고르는 모델 dropdown 선택값입니다. 생략하면 runtime 기본 모델로 저장됩니다.
   */
  model_id?: string;
  /**
   * agent 추가 화면의 이름 입력값입니다.
   */
  name: string;
  /**
   * agent 프로필 사진 URL입니다. createAIAgentProfileThumbnailUpload 응답의 profile_thumbnail_url 값을 저장합니다.
   */
  profile_thumbnail_url?: string;
  /**
   * 선택적인 생성 재시도 식별자입니다. ASCII 영숫자와 . _ : - 만 1~128바이트 허용합니다. 클라이언트는 동일 생성 의도와 전체 payload에 같은 값을 유지하며 최초 생성 요청을 시작한 시점부터 24시간 이내에만 재시도 보장을 사용합니다. 생략 시 기존처럼 각 요청이 별도의 agent를 생성합니다.
   */
  request_id?: string;
  /**
   * agent가 사용할 런타임 dropdown 선택값입니다.
   */
  runtime_id: string;
  /**
   * agent 공개 범위 radio 입력값입니다.
   */
  visibility: AgentVisibility;
}

/**
 * runtime 설정 화면에서 표시하는 desktop local daemon online/offline 상태입니다.
 */
export type DaemonAvailability = "online" | "offline";

/**
 * SaaS가 desktop local daemon에 전달할 수 있는 제어 command 종류입니다.
 */
export type DaemonControlAction = "start" | "restart" | "stop";

/**
 * daemon command가 접수된 뒤 client가 버튼/상태를 표시할 때 사용하는 제어 상태입니다.
 */
export type DaemonControlState = "idle" | "starting" | "restarting" | "stopping" | "failed";

/**
 * Optional body for explicit removal of the path task Agent participant; absence of assignment_id still requires the server to fence new executions before commit.
 */
export interface DeleteAIAgentTaskAgentAssignmentRequest {
  /**
   * Optional latest retained execution ID observed before participant removal; independent of execution status and omitted when no execution is retained.
   */
  assignment_id?: string;
  reason?: string;
}

/**
 * agent 삭제로 정리된 queued/running task 수를 포함한 응답입니다.
 */
export interface DeleteAgentResponse {
  agent_id: string;
  queued_tasks_unassigned: number;
  running_tasks_force_stopped: number;
  schema_version: string;
}

/**
 * daemon command가 SaaS에 접수된 뒤 client가 즉시 버튼과 runtime offline 상태를 갱신할 수 있도록 반환하는 응답입니다.
 */
export interface DeviceDaemonCommandResponse {
  accepted_at: string;
  action: DaemonControlAction;
  availability: DaemonAvailability;
  command_id: string;
  control_state: DaemonControlState;
  device_id: string;
  message: string;
  schema_version: string;
}

/**
 * runtime 설정 화면의 device-bound 내 기기 daemon 상세와 agent-bound 선택 Agent daemon 상세가 공유하는 응답입니다.
 */
export interface DeviceDaemonDetailResponse {
  daemon: DeviceDaemonRecord;
  schema_version: string;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준으로 접근 가능한 daemon들을 profile별로 모두 표시하기 위한 응답입니다.
 */
export interface DeviceDaemonListResponse {
  daemons: DeviceDaemonRecord[];
  device_id: string;
  schema_version: string;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 상세 표시와 제어 버튼 상태를 구성하는 read model입니다.
 */
export interface DeviceDaemonRecord {
  availability: DaemonAvailability;
  control_state: DaemonControlState;
  daemon_id?: string;
  device_display_name?: string;
  device_id: string;
  last_command_action?: DaemonControlAction;
  last_command_id?: string;
  last_command_requested_at?: string;
  last_seen_at?: string;
  owner_principal_id: string;
  pid?: number;
  profile?: string;
  started_at?: string;
  supported_actions: DaemonControlAction[];
  uptime_seconds?: number;
}

/**
 * agent 권한으로 접근 가능한 daemon 상세/제어 상태가 변경되었음을 client SSE로 전달하는 event입니다.
 */
export interface DeviceDaemonStatusEvent {
  daemon: DeviceDaemonRecord;
  event_type: "device_daemon_status_changed";
  schema_version: string;
}

/**
 * 데몬이 연결된 device와 해당 device에서 감지된 runtime 목록입니다.
 */
export interface DeviceRecord {
  daemon_last_seen_at?: string;
  device_id: string;
  display_name?: string;
  owner_principal_id: string;
  runtimes: RuntimeRecord[];
}

/**
 * 권한이 있는 principal이 볼 수 있는 device runtime 목록 응답입니다.
 */
export interface DeviceRuntimeListResponse {
  devices: DeviceRecord[];
  schema_version: string;
}

/**
 * device runtime 감지 결과가 갱신되었음을 알리는 SSE event입니다.
 */
export interface DeviceRuntimeSnapshotEvent {
  device: DeviceRecord;
  event_type: "device_runtime_snapshot";
  schema_version: string;
}

/**
 * control-plane API 오류 응답 envelope입니다.
 */
export interface ErrorEnvelope {
  error: string;
  schema_version: string;
}

/**
 * 원문 오류 대신 사용하는 비민감 provider 진단 코드입니다.
 */
export type ProviderDiagnosticCode = "none" | "executable-missing" | "login-required" | "version-unsupported" | "probe-failed" | "runtime-error";

/**
 * provider probe의 저카디널리티 상태입니다.
 */
export type ProviderHealthStatus = "healthy" | "degraded" | "unavailable" | "unknown";

/**
 * ProviderRecoveryCandidate 타입입니다.
 */
export interface ProviderRecoveryCandidate {
  /**
   * Explicit model present in target runtime inventory; max 128 bytes; no whitespace/control.
   */
  model_id: string;
  /**
   * claude/codex/cursor/openclaw; validated against same owner and device inventory.
   */
  provider: string;
}

/**
 * ProviderRecoveryPolicy 타입입니다.
 */
export interface ProviderRecoveryPolicy {
  /**
   * At most3 distinct providers, ordered; requires max_switches1.
   */
  fallbacks?: ProviderRecoveryCandidate[];
  /**
   * Including initial attempt; default3, bounds1..3.
   */
  max_attempts?: number;
  /**
   * Pre-dispatch recovery only; default30, bounds1..60.
   */
  max_elapsed_seconds?: number;
  /**
   * 0 by default; max1; explicit nonempty fallbacks required for1.
   */
  max_switches?: number;
}

/**
 * client에 노출되는 runtime online/offline 상태입니다.
 */
export type RuntimeAvailability = "online" | "offline";

/**
 * actor state reduction 전에 데몬이 감지한 runtime 상태입니다.
 */
export type RuntimeDetectionState = "detected" | "missing" | "error";

/**
 * device에 설치되어 device owner가 제어하는 runtime입니다.
 */
export type RuntimeKind = "codex" | "claude_code" | "cursor" | "openclaw" | "gemini" | "copilot" | "antigravity" | "gemini_google" | "muse";

/**
 * provider 로그인 복구 경로입니다. desktop-app은 데스크톱 앱/웹 로그인, cli는 provider CLI 로그인입니다.
 */
export type RuntimeLoginMethod = "desktop-app" | "cli";

/**
 * runtime이 제공하는 model 후보 record입니다. model_id는 runtime 범위 안에서만 의미가 있는 opaque identifier입니다.
 */
export interface RuntimeModelRecord {
  /**
   * 런타임이 보고한 해당 모델의 기본 추론 Effort입니다.
   */
  default_reasoning_effort?: string;
  is_default: boolean;
  label: string;
  model_id: string;
  /**
   * 해당 모델이 지원하는 추론 Effort 목록입니다.
   */
  reasoning_efforts?: string[];
}

/**
 * device에 설치되었거나 assignment 정책상 offline으로 유지되는 runtime record입니다.
 */
export interface RuntimeRecord {
  availability: RuntimeAvailability;
  detection_state: RuntimeDetectionState;
  device_id: string;
  diagnostic_code?: ProviderDiagnosticCode;
  /**
   * diagnostic_code에서 파생된 고정된 비민감 요약입니다.
   */
  diagnostic_summary?: string;
  has_assigned_agent: boolean;
  health_status?: ProviderHealthStatus;
  kind: RuntimeKind;
  last_detected_at?: string;
  login_method?: RuntimeLoginMethod;
  models: RuntimeModelRecord[];
  owner_principal_id?: string;
  /**
   * provider runtime이 자기 신고한 version 문자열입니다. UI 표시용 raw signal이며 capability/scheduling 분기 조건으로 사용하지 않습니다.
   */
  provider_version: string;
  /**
   * CLI 버전을 마지막으로 성공적으로 확인한 시각입니다. 실패 후 보존된 버전의 시각은 갱신하지 않으며, 알 수 없으면 생략합니다.
   */
  provider_version_observed_at?: string;
  requires_experimental_opt_in: boolean;
  runtime_id: string;
}

/**
 * task thread에서 agent 작업을 중단하기 위한 요청입니다.
 */
export interface StopAIAgentTaskRequest {
  agent_id?: string;
  reason?: string;
}

/**
 * 호환 task comment route로 agent에게 메시지를 전달하기 위한 요청입니다. 정식 command는 CreateAIAgentTaskThreadMessageRequest를 사용합니다.
 */
export interface SubmitAIAgentTaskCommentRequest {
  agent_id: string;
  body: string;
  source_comment_id?: string;
}

/**
 * TaskAgentParticipantCollection 타입입니다.
 */
export interface TaskAgentParticipantCollection {
  agents: TaskAgentParticipantRecord[];
}

/**
 * A persistent Agent participant, independent of execution state.
 */
export interface TaskAgentParticipantRecord {
  agent_id: string;
  is_owned_by_viewer: boolean;
  /**
   * At least one current active execution must be cancelled as part of participant removal; does not determine membership or the latest observed execution ID.
   */
  is_stop_required: boolean;
  /**
   * Latest retained execution ID for an observed-removal guard, independent of execution status; absent when no execution history is retained.
   */
  latest_assignment_id?: string;
  name: string;
  /**
   * 참여자 Agent의 고정 profile 색상입니다.
   */
  profile_color: AgentProfileColor;
  profile_thumbnail_url?: string;
}

/**
 * task participant에서 agent를 제거하며 active/queued 작업을 중단하기 위한 요청입니다.
 */
export interface UnassignAIAgentTaskRequest {
  agent_id: string;
  /**
   * Optional latest retained execution ID observed before participant removal; guards removal generation without defining membership or execution ownership.
   */
  assignment_id?: string;
  reason?: string;
}

/**
 * Figma agent 설정 화면에서 기존 agent의 프로필 사진 URL, 이름, 설명, 런타임, 모델, 공개 범위, 지침을 수정하기 위한 요청입니다. 새 이미지 파일은 createAIAgentProfileThumbnailUpload가 발급한 업로드 intent로 먼저 전송합니다.
 */
export interface UpdateAgentConfigurationRequest {
  /**
   * agent 설정 화면의 설명 입력값입니다.
   */
  description?: string;
  /**
   * agent 설정 화면의 지침 textarea 입력값입니다.
   */
  instruction?: string;
  /**
   * 선택 runtime의 RuntimeRecord.models[]에서 고르는 모델 dropdown 선택값입니다. 생략하면 runtime 기본 모델로 저장됩니다.
   */
  model_id?: string;
  /**
   * agent 설정 화면의 이름 입력값입니다.
   */
  name?: string;
  /**
   * 호환을 위해 받을 수 있는 무시되는 입력입니다. 생성 시 정해진 profile 색상은 이 요청으로 바뀌지 않습니다.
   */
  profile_color?: AgentProfileColor;
  /**
   * agent 프로필 사진 URL입니다. createAIAgentProfileThumbnailUpload 응답의 profile_thumbnail_url 값을 저장합니다.
   */
  profile_thumbnail_url?: string;
  reference_folders?: AgentReferenceFolders;
  /**
   * agent가 사용할 런타임 dropdown 선택값입니다.
   */
  runtime_id?: string;
  /**
   * agent 공개 범위 radio 입력값입니다.
   */
  visibility?: AgentVisibility;
}

/**
 * 앱에서 사용하는 fetch 구현을 주입하기 위한 타입입니다.
 */
export type RiidoFetcher = typeof fetch;

/**
 * control-plane 호출에 필요한 기본 설정입니다.
 * `baseUrl`은 예: `https://<control-plane-host>`처럼 마지막 슬래시 없이 전달해도 됩니다.
 * `aiAgentToken`은 기존 Riido 앱 로그인 토큰과 구분되는 AI Agent SaaS 전용 토큰입니다.
 * 요청에는 `X-Riido-AI-Agent-Token` 헤더로 전달됩니다.
 * `fetcher`는 테스트나 앱 공통 transport 래핑이 필요할 때만 주입합니다.
 */
export interface RiidoClientConfig {
  baseUrl: string;
  aiAgentToken: string;
  fetcher?: RiidoFetcher;
}

/**
 * 요청 단위로 전달할 수 있는 옵션입니다. AbortSignal과 viewer JWT를 전달합니다.
 */
export interface RiidoRequestOptions {
  signal?: AbortSignal;
  /** 호출자의 Riido 사용자 JWT입니다. 설정하면 `Authorization: Bearer`로 함께 보냅니다. 온보딩 완료처럼 viewer 증명이 필요한 요청에만 전달합니다. */
  viewerJwt?: string;
}

/**
 * React Query query option에 Riido 요청 옵션을 함께 전달하기 위한 타입입니다.
 */
export type RiidoQueryOptions<TData> = Omit<UseQueryOptions<TData>, 'queryKey' | 'queryFn'> & RiidoRequestOptions;

/**
 * React Query mutation option을 Riido endpoint 변수 타입과 묶은 타입입니다.
 */
export type RiidoMutationOptions<TData, TVariables> = UseMutationOptions<TData, Error, TVariables>;

function riidoViewerHeaders(options: RiidoRequestOptions): Record<string, string> {
  return options.viewerJwt ? { Authorization: `Bearer ${options.viewerJwt}` } : {};
}

async function riidoRequest<T>(config: RiidoClientConfig, path: string, init: RequestInit = {}): Promise<T> {
  const fetcher = config.fetcher ?? fetch;
  const response = await fetcher(`${config.baseUrl.replace(/\/$/, '')}${path}`, {
    ...init,
    headers: {
      Accept: 'application/json',
      'X-Riido-AI-Agent-Token': config.aiAgentToken,
      ...(init.body ? { 'Content-Type': 'application/json' } : {}),
      ...init.headers,
    },
  });
  if (!response.ok) {
    throw new Error(`Riido API ${response.status}: ${await response.text()}`);
  }
  return response.json() as Promise<T>;
}

async function riidoRawRequest(config: RiidoClientConfig, path: string, init: RequestInit = {}): Promise<Response> {
  const fetcher = config.fetcher ?? fetch;
  const response = await fetcher(`${config.baseUrl.replace(/\/$/, '')}${path}`, {
    ...init,
    headers: {
      'X-Riido-AI-Agent-Token': config.aiAgentToken,
      ...init.headers,
    },
  });
  if (!response.ok) {
    throw new Error(`Riido API ${response.status}: ${await response.text()}`);
  }
  return response;
}

/**
 * Figma agent 추가 화면에서 AI agent 설정을 생성합니다
 */
export async function createAIAgent(config: RiidoClientConfig, body: CreateAgentConfigurationRequest, options: RiidoRequestOptions = {}): Promise<AgentClientRecordResponse> {
  const path = "/v1/client/ai-agent/agents";
  return riidoRequest<AgentClientRecordResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * Figma agent 추가 화면에서 AI agent 설정을 생성합니다
 * mutation 함수에 전달하는 변수입니다.
 */
export interface CreateAIAgentMutationVariables {
  body: CreateAgentConfigurationRequest;
  options?: RiidoRequestOptions;
}

/**
 * Figma agent 추가 화면에서 AI agent 설정을 생성합니다
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function createAIAgentMutationKey(): readonly unknown[] {
  return ["createAIAgent"] as const;
}

/**
 * Figma agent 추가 화면에서 AI agent 설정을 생성합니다
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function createAIAgentMutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AgentClientRecordResponse, CreateAIAgentMutationVariables> = {}) {
  return {
    ...options,
    mutationKey: createAIAgentMutationKey(),
    mutationFn: (variables: CreateAIAgentMutationVariables) => createAIAgent(config, variables.body, variables.options ?? {}),
  };
}

/**
 * agent를 삭제하고 queued/running assignment를 강제로 정리합니다
 * 경로 파라미터입니다.
 */
export interface DeleteAIAgentPathParams {
  agent_id: string;
}

/**
 * agent를 삭제하고 queued/running assignment를 강제로 정리합니다
 */
export async function deleteAIAgent(config: RiidoClientConfig, params: DeleteAIAgentPathParams, options: RiidoRequestOptions = {}): Promise<DeleteAgentResponse> {
  const path = `/v1/client/ai-agent/agents/${params.agent_id}`;
  return riidoRequest<DeleteAgentResponse>(config, path, { method: 'DELETE', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * agent를 삭제하고 queued/running assignment를 강제로 정리합니다
 * mutation 함수에 전달하는 변수입니다.
 */
export interface DeleteAIAgentMutationVariables {
  params: DeleteAIAgentPathParams;
  options?: RiidoRequestOptions;
}

/**
 * agent를 삭제하고 queued/running assignment를 강제로 정리합니다
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function deleteAIAgentMutationKey(): readonly unknown[] {
  return ["deleteAIAgent"] as const;
}

/**
 * agent를 삭제하고 queued/running assignment를 강제로 정리합니다
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function deleteAIAgentMutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<DeleteAgentResponse, DeleteAIAgentMutationVariables> = {}) {
  return {
    ...options,
    mutationKey: deleteAIAgentMutationKey(),
    mutationFn: (variables: DeleteAIAgentMutationVariables) => deleteAIAgent(config, variables.params, variables.options ?? {}),
  };
}

/**
 * 할당된 task가 없을 때 agent 표시/설정 필드를 수정합니다
 * 경로 파라미터입니다.
 */
export interface UpdateAIAgentConfigurationPathParams {
  agent_id: string;
}

/**
 * 할당된 task가 없을 때 agent 표시/설정 필드를 수정합니다
 */
export async function updateAIAgentConfiguration(config: RiidoClientConfig, params: UpdateAIAgentConfigurationPathParams, body: UpdateAgentConfigurationRequest, options: RiidoRequestOptions = {}): Promise<AgentClientRecordResponse> {
  const path = `/v1/client/ai-agent/agents/${params.agent_id}`;
  return riidoRequest<AgentClientRecordResponse>(config, path, { method: 'PATCH', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * 할당된 task가 없을 때 agent 표시/설정 필드를 수정합니다
 * mutation 함수에 전달하는 변수입니다.
 */
export interface UpdateAIAgentConfigurationMutationVariables {
  params: UpdateAIAgentConfigurationPathParams;
  body: UpdateAgentConfigurationRequest;
  options?: RiidoRequestOptions;
}

/**
 * 할당된 task가 없을 때 agent 표시/설정 필드를 수정합니다
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function updateAIAgentConfigurationMutationKey(): readonly unknown[] {
  return ["updateAIAgentConfiguration"] as const;
}

/**
 * 할당된 task가 없을 때 agent 표시/설정 필드를 수정합니다
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function updateAIAgentConfigurationMutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AgentClientRecordResponse, UpdateAIAgentConfigurationMutationVariables> = {}) {
  return {
    ...options,
    mutationKey: updateAIAgentConfigurationMutationKey(),
    mutationFn: (variables: UpdateAIAgentConfigurationMutationVariables) => updateAIAgentConfiguration(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 상세를 조회합니다
 * 경로 파라미터입니다.
 */
export interface GetAIAgentDaemonPathParams {
  agent_id: string;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 상세를 조회합니다
 */
export async function getAIAgentDaemon(config: RiidoClientConfig, params: GetAIAgentDaemonPathParams, options: RiidoRequestOptions = {}): Promise<DeviceDaemonDetailResponse> {
  const path = `/v1/client/ai-agent/agents/${params.agent_id}/daemon`;
  return riidoRequest<DeviceDaemonDetailResponse>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 상세를 조회합니다
 * cache tag: `aiAgent.agents.daemon`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function getAIAgentDaemonQueryKeyRoot(): readonly unknown[] {
  return ["aiAgent.agents.daemon"] as const;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 상세를 조회합니다
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function getAIAgentDaemonQueryKey(params: GetAIAgentDaemonPathParams): readonly unknown[] {
  return [...getAIAgentDaemonQueryKeyRoot(), params] as const;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 상세를 조회합니다
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function getAIAgentDaemonQueryOptions(config: RiidoClientConfig, params: GetAIAgentDaemonPathParams, options: RiidoQueryOptions<DeviceDaemonDetailResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: getAIAgentDaemonQueryKey(params),
    queryFn: () => getAIAgentDaemon(config, params, { signal }),
  };
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 재시작을 요청합니다
 * 경로 파라미터입니다.
 */
export interface RestartAIAgentDaemonPathParams {
  agent_id: string;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 재시작을 요청합니다
 */
export async function restartAIAgentDaemon(config: RiidoClientConfig, params: RestartAIAgentDaemonPathParams, body: ControlDeviceDaemonRequest, options: RiidoRequestOptions = {}): Promise<DeviceDaemonCommandResponse> {
  const path = `/v1/client/ai-agent/agents/${params.agent_id}/daemon/restart`;
  return riidoRequest<DeviceDaemonCommandResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 재시작을 요청합니다
 * mutation 함수에 전달하는 변수입니다.
 */
export interface RestartAIAgentDaemonMutationVariables {
  params: RestartAIAgentDaemonPathParams;
  body: ControlDeviceDaemonRequest;
  options?: RiidoRequestOptions;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 재시작을 요청합니다
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function restartAIAgentDaemonMutationKey(): readonly unknown[] {
  return ["restartAIAgentDaemon"] as const;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 재시작을 요청합니다
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function restartAIAgentDaemonMutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<DeviceDaemonCommandResponse, RestartAIAgentDaemonMutationVariables> = {}) {
  return {
    ...options,
    mutationKey: restartAIAgentDaemonMutationKey(),
    mutationFn: (variables: RestartAIAgentDaemonMutationVariables) => restartAIAgentDaemon(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 시작을 요청합니다
 * 경로 파라미터입니다.
 */
export interface StartAIAgentDaemonPathParams {
  agent_id: string;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 시작을 요청합니다
 */
export async function startAIAgentDaemon(config: RiidoClientConfig, params: StartAIAgentDaemonPathParams, body: ControlDeviceDaemonRequest, options: RiidoRequestOptions = {}): Promise<DeviceDaemonCommandResponse> {
  const path = `/v1/client/ai-agent/agents/${params.agent_id}/daemon/start`;
  return riidoRequest<DeviceDaemonCommandResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 시작을 요청합니다
 * mutation 함수에 전달하는 변수입니다.
 */
export interface StartAIAgentDaemonMutationVariables {
  params: StartAIAgentDaemonPathParams;
  body: ControlDeviceDaemonRequest;
  options?: RiidoRequestOptions;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 시작을 요청합니다
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function startAIAgentDaemonMutationKey(): readonly unknown[] {
  return ["startAIAgentDaemon"] as const;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 시작을 요청합니다
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function startAIAgentDaemonMutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<DeviceDaemonCommandResponse, StartAIAgentDaemonMutationVariables> = {}) {
  return {
    ...options,
    mutationKey: startAIAgentDaemonMutationKey(),
    mutationFn: (variables: StartAIAgentDaemonMutationVariables) => startAIAgentDaemon(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 중지를 요청합니다
 * 경로 파라미터입니다.
 */
export interface StopAIAgentDaemonPathParams {
  agent_id: string;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 중지를 요청합니다
 */
export async function stopAIAgentDaemon(config: RiidoClientConfig, params: StopAIAgentDaemonPathParams, body: ControlDeviceDaemonRequest, options: RiidoRequestOptions = {}): Promise<DeviceDaemonCommandResponse> {
  const path = `/v1/client/ai-agent/agents/${params.agent_id}/daemon/stop`;
  return riidoRequest<DeviceDaemonCommandResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 중지를 요청합니다
 * mutation 함수에 전달하는 변수입니다.
 */
export interface StopAIAgentDaemonMutationVariables {
  params: StopAIAgentDaemonPathParams;
  body: ControlDeviceDaemonRequest;
  options?: RiidoRequestOptions;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 중지를 요청합니다
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function stopAIAgentDaemonMutationKey(): readonly unknown[] {
  return ["stopAIAgentDaemon"] as const;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 중지를 요청합니다
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function stopAIAgentDaemonMutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<DeviceDaemonCommandResponse, StopAIAgentDaemonMutationVariables> = {}) {
  return {
    ...options,
    mutationKey: stopAIAgentDaemonMutationKey(),
    mutationFn: (variables: StopAIAgentDaemonMutationVariables) => stopAIAgentDaemon(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * 에이전트 현재 작업·큐·실행 기록·활동을 조회합니다.
 * 경로 파라미터입니다.
 */
export interface GetAgentDashboardPathParams {
  agent_id: string;
  page?: number;
  section?: string;
}

/**
 * 에이전트 현재 작업·큐·실행 기록·활동을 조회합니다.
 */
export async function getAgentDashboard(config: RiidoClientConfig, params: GetAgentDashboardPathParams, options: RiidoRequestOptions = {}): Promise<AgentDashboardResponse> {
  const path = `/v1/client/ai-agent/agents/${params.agent_id}/dashboard`;
  const query = new URLSearchParams();
  if (params.page !== undefined) query.set("page", String(params.page));
  if (params.section !== undefined) query.set("section", String(params.section));
  const requestPath = query.size ? `${path}?${query.toString()}` : path;
  return riidoRequest<AgentDashboardResponse>(config, requestPath, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * 에이전트 현재 작업·큐·실행 기록·활동을 조회합니다.
 * cache tag: `aiAgent.agents.dashboard`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function getAgentDashboardQueryKeyRoot(): readonly unknown[] {
  return ["aiAgent.agents.dashboard"] as const;
}

/**
 * 에이전트 현재 작업·큐·실행 기록·활동을 조회합니다.
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function getAgentDashboardQueryKey(params: GetAgentDashboardPathParams): readonly unknown[] {
  return [...getAgentDashboardQueryKeyRoot(), params] as const;
}

/**
 * 에이전트 현재 작업·큐·실행 기록·활동을 조회합니다.
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function getAgentDashboardQueryOptions(config: RiidoClientConfig, params: GetAgentDashboardPathParams, options: RiidoQueryOptions<AgentDashboardResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: getAgentDashboardQueryKey(params),
    queryFn: () => getAgentDashboard(config, params, { signal }),
  };
}

/**
 * client control 활성화 전에 agent 수정 가능 여부를 조회합니다
 * 경로 파라미터입니다.
 */
export interface GetAIAgentEditabilityPathParams {
  agent_id: string;
}

/**
 * client control 활성화 전에 agent 수정 가능 여부를 조회합니다
 */
export async function getAIAgentEditability(config: RiidoClientConfig, params: GetAIAgentEditabilityPathParams, options: RiidoRequestOptions = {}): Promise<AgentEditabilityResponse> {
  const path = `/v1/client/ai-agent/agents/${params.agent_id}/editability`;
  return riidoRequest<AgentEditabilityResponse>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * client control 활성화 전에 agent 수정 가능 여부를 조회합니다
 * cache tag: `aiAgent.agents.editability`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function getAIAgentEditabilityQueryKeyRoot(): readonly unknown[] {
  return ["aiAgent.agents.editability"] as const;
}

/**
 * client control 활성화 전에 agent 수정 가능 여부를 조회합니다
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function getAIAgentEditabilityQueryKey(params: GetAIAgentEditabilityPathParams): readonly unknown[] {
  return [...getAIAgentEditabilityQueryKeyRoot(), params] as const;
}

/**
 * client control 활성화 전에 agent 수정 가능 여부를 조회합니다
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function getAIAgentEditabilityQueryOptions(config: RiidoClientConfig, params: GetAIAgentEditabilityPathParams, options: RiidoQueryOptions<AgentEditabilityResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: getAIAgentEditabilityQueryKey(params),
    queryFn: () => getAIAgentEditability(config, params, { signal }),
  };
}

/**
 * web 또는 desktop webview client의 AI Agent 설정/온보딩 초기 데이터와 bootstrap.agents[] agent list를 조회합니다
 */
export async function getAIAgentClientBootstrap(config: RiidoClientConfig, options: RiidoRequestOptions = {}): Promise<ClientBootstrapResponse> {
  const path = "/v1/client/ai-agent/bootstrap";
  return riidoRequest<ClientBootstrapResponse>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * web 또는 desktop webview client의 AI Agent 설정/온보딩 초기 데이터와 bootstrap.agents[] agent list를 조회합니다
 * cache tag: `aiAgent.bootstrap`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function getAIAgentClientBootstrapQueryKeyRoot(): readonly unknown[] {
  return ["aiAgent.bootstrap"] as const;
}

/**
 * web 또는 desktop webview client의 AI Agent 설정/온보딩 초기 데이터와 bootstrap.agents[] agent list를 조회합니다
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function getAIAgentClientBootstrapQueryKey(): readonly unknown[] {
  return [...getAIAgentClientBootstrapQueryKeyRoot()] as const;
}

/**
 * web 또는 desktop webview client의 AI Agent 설정/온보딩 초기 데이터와 bootstrap.agents[] agent list를 조회합니다
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function getAIAgentClientBootstrapQueryOptions(config: RiidoClientConfig, options: RiidoQueryOptions<ClientBootstrapResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: getAIAgentClientBootstrapQueryKey(),
    queryFn: () => getAIAgentClientBootstrap(config, { signal }),
  };
}

/**
 * 권한이 확인된 principal의 device runtime 상태를 조회합니다
 */
export async function listAIAgentDeviceRuntimes(config: RiidoClientConfig, options: RiidoRequestOptions = {}): Promise<DeviceRuntimeListResponse> {
  const path = "/v1/client/ai-agent/devices";
  return riidoRequest<DeviceRuntimeListResponse>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * 권한이 확인된 principal의 device runtime 상태를 조회합니다
 * cache tag: `aiAgent.devices.runtimes`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function listAIAgentDeviceRuntimesQueryKeyRoot(): readonly unknown[] {
  return ["aiAgent.devices.runtimes"] as const;
}

/**
 * 권한이 확인된 principal의 device runtime 상태를 조회합니다
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function listAIAgentDeviceRuntimesQueryKey(): readonly unknown[] {
  return [...listAIAgentDeviceRuntimesQueryKeyRoot()] as const;
}

/**
 * 권한이 확인된 principal의 device runtime 상태를 조회합니다
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function listAIAgentDeviceRuntimesQueryOptions(config: RiidoClientConfig, options: RiidoQueryOptions<DeviceRuntimeListResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: listAIAgentDeviceRuntimesQueryKey(),
    queryFn: () => listAIAgentDeviceRuntimes(config, { signal }),
  };
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 상세를 조회합니다
 * 경로 파라미터입니다.
 */
export interface GetAIAgentDeviceDaemonPathParams {
  device_id: string;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 상세를 조회합니다
 */
export async function getAIAgentDeviceDaemon(config: RiidoClientConfig, params: GetAIAgentDeviceDaemonPathParams, options: RiidoRequestOptions = {}): Promise<DeviceDaemonDetailResponse> {
  const path = `/v1/client/ai-agent/devices/${params.device_id}/daemon`;
  return riidoRequest<DeviceDaemonDetailResponse>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 상세를 조회합니다
 * cache tag: `aiAgent.devices.daemon`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function getAIAgentDeviceDaemonQueryKeyRoot(): readonly unknown[] {
  return ["aiAgent.devices.daemon"] as const;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 상세를 조회합니다
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function getAIAgentDeviceDaemonQueryKey(params: GetAIAgentDeviceDaemonPathParams): readonly unknown[] {
  return [...getAIAgentDeviceDaemonQueryKeyRoot(), params] as const;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 상세를 조회합니다
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function getAIAgentDeviceDaemonQueryOptions(config: RiidoClientConfig, params: GetAIAgentDeviceDaemonPathParams, options: RiidoQueryOptions<DeviceDaemonDetailResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: getAIAgentDeviceDaemonQueryKey(params),
    queryFn: () => getAIAgentDeviceDaemon(config, params, { signal }),
  };
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 재시작을 요청합니다
 * 경로 파라미터입니다.
 */
export interface RestartAIAgentDeviceDaemonPathParams {
  device_id: string;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 재시작을 요청합니다
 */
export async function restartAIAgentDeviceDaemon(config: RiidoClientConfig, params: RestartAIAgentDeviceDaemonPathParams, body: ControlDeviceDaemonRequest, options: RiidoRequestOptions = {}): Promise<DeviceDaemonCommandResponse> {
  const path = `/v1/client/ai-agent/devices/${params.device_id}/daemon/restart`;
  return riidoRequest<DeviceDaemonCommandResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 재시작을 요청합니다
 * mutation 함수에 전달하는 변수입니다.
 */
export interface RestartAIAgentDeviceDaemonMutationVariables {
  params: RestartAIAgentDeviceDaemonPathParams;
  body: ControlDeviceDaemonRequest;
  options?: RiidoRequestOptions;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 재시작을 요청합니다
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function restartAIAgentDeviceDaemonMutationKey(): readonly unknown[] {
  return ["restartAIAgentDeviceDaemon"] as const;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 재시작을 요청합니다
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function restartAIAgentDeviceDaemonMutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<DeviceDaemonCommandResponse, RestartAIAgentDeviceDaemonMutationVariables> = {}) {
  return {
    ...options,
    mutationKey: restartAIAgentDeviceDaemonMutationKey(),
    mutationFn: (variables: RestartAIAgentDeviceDaemonMutationVariables) => restartAIAgentDeviceDaemon(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 시작을 요청합니다
 * 경로 파라미터입니다.
 */
export interface StartAIAgentDeviceDaemonPathParams {
  device_id: string;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 시작을 요청합니다
 */
export async function startAIAgentDeviceDaemon(config: RiidoClientConfig, params: StartAIAgentDeviceDaemonPathParams, body: ControlDeviceDaemonRequest, options: RiidoRequestOptions = {}): Promise<DeviceDaemonCommandResponse> {
  const path = `/v1/client/ai-agent/devices/${params.device_id}/daemon/start`;
  return riidoRequest<DeviceDaemonCommandResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 시작을 요청합니다
 * mutation 함수에 전달하는 변수입니다.
 */
export interface StartAIAgentDeviceDaemonMutationVariables {
  params: StartAIAgentDeviceDaemonPathParams;
  body: ControlDeviceDaemonRequest;
  options?: RiidoRequestOptions;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 시작을 요청합니다
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function startAIAgentDeviceDaemonMutationKey(): readonly unknown[] {
  return ["startAIAgentDeviceDaemon"] as const;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 시작을 요청합니다
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function startAIAgentDeviceDaemonMutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<DeviceDaemonCommandResponse, StartAIAgentDeviceDaemonMutationVariables> = {}) {
  return {
    ...options,
    mutationKey: startAIAgentDeviceDaemonMutationKey(),
    mutationFn: (variables: StartAIAgentDeviceDaemonMutationVariables) => startAIAgentDeviceDaemon(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 중지를 요청합니다
 * 경로 파라미터입니다.
 */
export interface StopAIAgentDeviceDaemonPathParams {
  device_id: string;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 중지를 요청합니다
 */
export async function stopAIAgentDeviceDaemon(config: RiidoClientConfig, params: StopAIAgentDeviceDaemonPathParams, body: ControlDeviceDaemonRequest, options: RiidoRequestOptions = {}): Promise<DeviceDaemonCommandResponse> {
  const path = `/v1/client/ai-agent/devices/${params.device_id}/daemon/stop`;
  return riidoRequest<DeviceDaemonCommandResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 중지를 요청합니다
 * mutation 함수에 전달하는 변수입니다.
 */
export interface StopAIAgentDeviceDaemonMutationVariables {
  params: StopAIAgentDeviceDaemonPathParams;
  body: ControlDeviceDaemonRequest;
  options?: RiidoRequestOptions;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 중지를 요청합니다
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function stopAIAgentDeviceDaemonMutationKey(): readonly unknown[] {
  return ["stopAIAgentDeviceDaemon"] as const;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 중지를 요청합니다
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function stopAIAgentDeviceDaemonMutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<DeviceDaemonCommandResponse, StopAIAgentDeviceDaemonMutationVariables> = {}) {
  return {
    ...options,
    mutationKey: stopAIAgentDeviceDaemonMutationKey(),
    mutationFn: (variables: StopAIAgentDeviceDaemonMutationVariables) => stopAIAgentDeviceDaemon(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 목록을 조회합니다
 * 경로 파라미터입니다.
 */
export interface ListAIAgentDeviceDaemonsPathParams {
  device_id: string;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 목록을 조회합니다
 */
export async function listAIAgentDeviceDaemons(config: RiidoClientConfig, params: ListAIAgentDeviceDaemonsPathParams, options: RiidoRequestOptions = {}): Promise<DeviceDaemonListResponse> {
  const path = `/v1/client/ai-agent/devices/${params.device_id}/daemons`;
  return riidoRequest<DeviceDaemonListResponse>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 목록을 조회합니다
 * cache tag: `aiAgent.devices.daemons`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function listAIAgentDeviceDaemonsQueryKeyRoot(): readonly unknown[] {
  return ["aiAgent.devices.daemons"] as const;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 목록을 조회합니다
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function listAIAgentDeviceDaemonsQueryKey(params: ListAIAgentDeviceDaemonsPathParams): readonly unknown[] {
  return [...listAIAgentDeviceDaemonsQueryKeyRoot(), params] as const;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 목록을 조회합니다
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function listAIAgentDeviceDaemonsQueryOptions(config: RiidoClientConfig, params: ListAIAgentDeviceDaemonsPathParams, options: RiidoQueryOptions<DeviceDaemonListResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: listAIAgentDeviceDaemonsQueryKey(params),
    queryFn: () => listAIAgentDeviceDaemons(config, params, { signal }),
  };
}

/**
 * editability, work status, runtime snapshot, task-thread progress에 대한 AI Agent client update를 스트리밍합니다
 */
export async function streamAIAgentClientEvents(config: RiidoClientConfig, options: RiidoRequestOptions = {}): Promise<Response> {
  const path = "/v1/client/ai-agent/events";
  return riidoRawRequest(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * editability, work status, runtime snapshot, task-thread progress에 대한 AI Agent client update를 스트리밍합니다
 * cache tag: `aiAgent.events.stream`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function streamAIAgentClientEventsQueryKeyRoot(): readonly unknown[] {
  return ["aiAgent.events.stream"] as const;
}

/**
 * editability, work status, runtime snapshot, task-thread progress에 대한 AI Agent client update를 스트리밍합니다
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function streamAIAgentClientEventsQueryKey(): readonly unknown[] {
  return [...streamAIAgentClientEventsQueryKeyRoot()] as const;
}

/**
 * editability, work status, runtime snapshot, task-thread progress에 대한 AI Agent client update를 스트리밍합니다
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function streamAIAgentClientEventsQueryOptions(config: RiidoClientConfig, options: RiidoQueryOptions<Response> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: streamAIAgentClientEventsQueryKey(),
    queryFn: () => streamAIAgentClientEvents(config, { signal }),
  };
}

/**
 * AI Agent 온보딩에서 사용할 서버 제공 fixture 목록을 조회합니다
 */
export async function listAIAgentOnboardingFixtures(config: RiidoClientConfig, options: RiidoRequestOptions = {}): Promise<AgentOnboardingFixtureListResponse> {
  const path = "/v1/client/ai-agent/onboarding/fixtures";
  return riidoRequest<AgentOnboardingFixtureListResponse>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * AI Agent 온보딩에서 사용할 서버 제공 fixture 목록을 조회합니다
 * cache tag: `aiAgent.onboarding.fixtures`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function listAIAgentOnboardingFixturesQueryKeyRoot(): readonly unknown[] {
  return ["aiAgent.onboarding.fixtures"] as const;
}

/**
 * AI Agent 온보딩에서 사용할 서버 제공 fixture 목록을 조회합니다
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function listAIAgentOnboardingFixturesQueryKey(): readonly unknown[] {
  return [...listAIAgentOnboardingFixturesQueryKeyRoot()] as const;
}

/**
 * AI Agent 온보딩에서 사용할 서버 제공 fixture 목록을 조회합니다
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function listAIAgentOnboardingFixturesQueryOptions(config: RiidoClientConfig, options: RiidoQueryOptions<AgentOnboardingFixtureListResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: listAIAgentOnboardingFixturesQueryKey(),
    queryFn: () => listAIAgentOnboardingFixtures(config, { signal }),
  };
}

/**
 * 선택한 onboarding fixture를 기준으로 일반 AI agent를 생성합니다
 * 경로 파라미터입니다.
 */
export interface CreateAIAgentFromOnboardingFixturePathParams {
  fixture_id: string;
}

/**
 * 선택한 onboarding fixture를 기준으로 일반 AI agent를 생성합니다
 */
export async function createAIAgentFromOnboardingFixture(config: RiidoClientConfig, params: CreateAIAgentFromOnboardingFixturePathParams, body: CreateOnboardingAgentRequest, options: RiidoRequestOptions = {}): Promise<AgentClientRecordResponse> {
  const path = `/v1/client/ai-agent/onboarding/fixtures/${params.fixture_id}/agents`;
  return riidoRequest<AgentClientRecordResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * 선택한 onboarding fixture를 기준으로 일반 AI agent를 생성합니다
 * mutation 함수에 전달하는 변수입니다.
 */
export interface CreateAIAgentFromOnboardingFixtureMutationVariables {
  params: CreateAIAgentFromOnboardingFixturePathParams;
  body: CreateOnboardingAgentRequest;
  options?: RiidoRequestOptions;
}

/**
 * 선택한 onboarding fixture를 기준으로 일반 AI agent를 생성합니다
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function createAIAgentFromOnboardingFixtureMutationKey(): readonly unknown[] {
  return ["createAIAgentFromOnboardingFixture"] as const;
}

/**
 * 선택한 onboarding fixture를 기준으로 일반 AI agent를 생성합니다
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function createAIAgentFromOnboardingFixtureMutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AgentClientRecordResponse, CreateAIAgentFromOnboardingFixtureMutationVariables> = {}) {
  return {
    ...options,
    mutationKey: createAIAgentFromOnboardingFixtureMutationKey(),
    mutationFn: (variables: CreateAIAgentFromOnboardingFixtureMutationVariables) => createAIAgentFromOnboardingFixture(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * AI agent 프로필 썸네일 업로드 intent를 발급합니다
 */
export async function createAIAgentProfileThumbnailUpload(config: RiidoClientConfig, body: CreateAgentProfileThumbnailUploadRequest, options: RiidoRequestOptions = {}): Promise<AgentProfileThumbnailUploadResponse> {
  const path = "/v1/client/ai-agent/profile-thumbnails/uploads";
  return riidoRequest<AgentProfileThumbnailUploadResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * AI agent 프로필 썸네일 업로드 intent를 발급합니다
 * mutation 함수에 전달하는 변수입니다.
 */
export interface CreateAIAgentProfileThumbnailUploadMutationVariables {
  body: CreateAgentProfileThumbnailUploadRequest;
  options?: RiidoRequestOptions;
}

/**
 * AI agent 프로필 썸네일 업로드 intent를 발급합니다
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function createAIAgentProfileThumbnailUploadMutationKey(): readonly unknown[] {
  return ["createAIAgentProfileThumbnailUpload"] as const;
}

/**
 * AI agent 프로필 썸네일 업로드 intent를 발급합니다
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function createAIAgentProfileThumbnailUploadMutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AgentProfileThumbnailUploadResponse, CreateAIAgentProfileThumbnailUploadMutationVariables> = {}) {
  return {
    ...options,
    mutationKey: createAIAgentProfileThumbnailUploadMutationKey(),
    mutationFn: (variables: CreateAIAgentProfileThumbnailUploadMutationVariables) => createAIAgentProfileThumbnailUpload(config, variables.body, variables.options ?? {}),
  };
}

/**
 * 실행에서 읽은 자료 기록을 현재 viewer 권한으로 조회합니다.
 * 경로 파라미터입니다.
 */
export interface ListAIAgentRunReadsPathParams {
  run_id: string;
  page?: number;
}

/**
 * 실행에서 읽은 자료 기록을 현재 viewer 권한으로 조회합니다.
 */
export async function listAIAgentRunReads(config: RiidoClientConfig, params: ListAIAgentRunReadsPathParams, options: RiidoRequestOptions = {}): Promise<AIAgentRunReadsResponse> {
  const path = `/v1/client/ai-agent/runs/${params.run_id}/reads`;
  const query = new URLSearchParams();
  if (params.page !== undefined) query.set("page", String(params.page));
  const requestPath = query.size ? `${path}?${query.toString()}` : path;
  return riidoRequest<AIAgentRunReadsResponse>(config, requestPath, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * 실행에서 읽은 자료 기록을 현재 viewer 권한으로 조회합니다.
 * cache tag: `v1.runs.reads`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function listAIAgentRunReadsQueryKeyRoot(): readonly unknown[] {
  return ["v1.runs.reads"] as const;
}

/**
 * 실행에서 읽은 자료 기록을 현재 viewer 권한으로 조회합니다.
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function listAIAgentRunReadsQueryKey(params: ListAIAgentRunReadsPathParams): readonly unknown[] {
  return [...listAIAgentRunReadsQueryKeyRoot(), params] as const;
}

/**
 * 실행에서 읽은 자료 기록을 현재 viewer 권한으로 조회합니다.
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function listAIAgentRunReadsQueryOptions(config: RiidoClientConfig, params: ListAIAgentRunReadsPathParams, options: RiidoQueryOptions<AIAgentRunReadsResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: listAIAgentRunReadsQueryKey(params),
    queryFn: () => listAIAgentRunReads(config, params, { signal }),
  };
}

/**
 * task participant dropdown에서 할당 가능한 agent 목록을 조회합니다
 * 경로 파라미터입니다.
 */
export interface ListAIAgentTaskAssignableAgentsPathParams {
  task_id: string;
}

/**
 * task participant dropdown에서 할당 가능한 agent 목록을 조회합니다
 */
export async function listAIAgentTaskAssignableAgents(config: RiidoClientConfig, params: ListAIAgentTaskAssignableAgentsPathParams, options: RiidoRequestOptions = {}): Promise<AgentClientListResponse> {
  const path = `/v1/client/ai-agent/tasks/${params.task_id}/assignable-agents`;
  return riidoRequest<AgentClientListResponse>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * task participant dropdown에서 할당 가능한 agent 목록을 조회합니다
 * cache tag: `aiAgent.tasks.assignableAgents`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function listAIAgentTaskAssignableAgentsQueryKeyRoot(): readonly unknown[] {
  return ["aiAgent.tasks.assignableAgents"] as const;
}

/**
 * task participant dropdown에서 할당 가능한 agent 목록을 조회합니다
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function listAIAgentTaskAssignableAgentsQueryKey(params: ListAIAgentTaskAssignableAgentsPathParams): readonly unknown[] {
  return [...listAIAgentTaskAssignableAgentsQueryKeyRoot(), params] as const;
}

/**
 * task participant dropdown에서 할당 가능한 agent 목록을 조회합니다
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function listAIAgentTaskAssignableAgentsQueryOptions(config: RiidoClientConfig, params: ListAIAgentTaskAssignableAgentsPathParams, options: RiidoQueryOptions<AgentClientListResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: listAIAgentTaskAssignableAgentsQueryKey(params),
    queryFn: () => listAIAgentTaskAssignableAgents(config, params, { signal }),
  };
}

/**
 * task participant에서 AI agent를 제거하고 작업을 중단합니다
 * 경로 파라미터입니다.
 */
export interface UnassignAIAgentTaskPathParams {
  task_id: string;
}

/**
 * task participant에서 AI agent를 제거하고 작업을 중단합니다
 */
export async function unassignAIAgentTask(config: RiidoClientConfig, params: UnassignAIAgentTaskPathParams, body: UnassignAIAgentTaskRequest, options: RiidoRequestOptions = {}): Promise<AIAgentTaskActionResponse> {
  const path = `/v1/client/ai-agent/tasks/${params.task_id}/assignment`;
  return riidoRequest<AIAgentTaskActionResponse>(config, path, { method: 'DELETE', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * task participant에서 AI agent를 제거하고 작업을 중단합니다
 * mutation 함수에 전달하는 변수입니다.
 */
export interface UnassignAIAgentTaskMutationVariables {
  params: UnassignAIAgentTaskPathParams;
  body: UnassignAIAgentTaskRequest;
  options?: RiidoRequestOptions;
}

/**
 * task participant에서 AI agent를 제거하고 작업을 중단합니다
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function unassignAIAgentTaskMutationKey(): readonly unknown[] {
  return ["unassignAIAgentTask"] as const;
}

/**
 * task participant에서 AI agent를 제거하고 작업을 중단합니다
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function unassignAIAgentTaskMutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AIAgentTaskActionResponse, UnassignAIAgentTaskMutationVariables> = {}) {
  return {
    ...options,
    mutationKey: unassignAIAgentTaskMutationKey(),
    mutationFn: (variables: UnassignAIAgentTaskMutationVariables) => unassignAIAgentTask(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * task participant dropdown에서 AI agent를 배정합니다
 * 경로 파라미터입니다.
 */
export interface AssignAIAgentTaskPathParams {
  task_id: string;
}

/**
 * task participant dropdown에서 AI agent를 배정합니다
 */
export async function assignAIAgentTask(config: RiidoClientConfig, params: AssignAIAgentTaskPathParams, body: AssignAIAgentTaskRequest, options: RiidoRequestOptions = {}): Promise<AIAgentTaskActionResponse> {
  const path = `/v1/client/ai-agent/tasks/${params.task_id}/assignment`;
  return riidoRequest<AIAgentTaskActionResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * task participant dropdown에서 AI agent를 배정합니다
 * mutation 함수에 전달하는 변수입니다.
 */
export interface AssignAIAgentTaskMutationVariables {
  params: AssignAIAgentTaskPathParams;
  body: AssignAIAgentTaskRequest;
  options?: RiidoRequestOptions;
}

/**
 * task participant dropdown에서 AI agent를 배정합니다
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function assignAIAgentTaskMutationKey(): readonly unknown[] {
  return ["assignAIAgentTask"] as const;
}

/**
 * task participant dropdown에서 AI agent를 배정합니다
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function assignAIAgentTaskMutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AIAgentTaskActionResponse, AssignAIAgentTaskMutationVariables> = {}) {
  return {
    ...options,
    mutationKey: assignAIAgentTaskMutationKey(),
    mutationFn: (variables: AssignAIAgentTaskMutationVariables) => assignAIAgentTask(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * 호환 task comment route로 AI agent에게 메시지를 전달합니다
 * 경로 파라미터입니다.
 */
export interface SubmitAIAgentTaskCommentPathParams {
  task_id: string;
}

/**
 * 호환 task comment route로 AI agent에게 메시지를 전달합니다
 */
export async function submitAIAgentTaskComment(config: RiidoClientConfig, params: SubmitAIAgentTaskCommentPathParams, body: SubmitAIAgentTaskCommentRequest, options: RiidoRequestOptions = {}): Promise<AIAgentTaskActionResponse> {
  const path = `/v1/client/ai-agent/tasks/${params.task_id}/comments`;
  return riidoRequest<AIAgentTaskActionResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * 호환 task comment route로 AI agent에게 메시지를 전달합니다
 * mutation 함수에 전달하는 변수입니다.
 */
export interface SubmitAIAgentTaskCommentMutationVariables {
  params: SubmitAIAgentTaskCommentPathParams;
  body: SubmitAIAgentTaskCommentRequest;
  options?: RiidoRequestOptions;
}

/**
 * 호환 task comment route로 AI agent에게 메시지를 전달합니다
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function submitAIAgentTaskCommentMutationKey(): readonly unknown[] {
  return ["submitAIAgentTaskComment"] as const;
}

/**
 * 호환 task comment route로 AI agent에게 메시지를 전달합니다
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function submitAIAgentTaskCommentMutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AIAgentTaskActionResponse, SubmitAIAgentTaskCommentMutationVariables> = {}) {
  return {
    ...options,
    mutationKey: submitAIAgentTaskCommentMutationKey(),
    mutationFn: (variables: SubmitAIAgentTaskCommentMutationVariables) => submitAIAgentTaskComment(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * task thread의 stop action으로 AI agent 작업을 중단합니다
 * 경로 파라미터입니다.
 */
export interface StopAIAgentTaskPathParams {
  task_id: string;
}

/**
 * task thread의 stop action으로 AI agent 작업을 중단합니다
 */
export async function stopAIAgentTask(config: RiidoClientConfig, params: StopAIAgentTaskPathParams, body: StopAIAgentTaskRequest, options: RiidoRequestOptions = {}): Promise<AIAgentTaskActionResponse> {
  const path = `/v1/client/ai-agent/tasks/${params.task_id}/stop`;
  return riidoRequest<AIAgentTaskActionResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * task thread의 stop action으로 AI agent 작업을 중단합니다
 * mutation 함수에 전달하는 변수입니다.
 */
export interface StopAIAgentTaskMutationVariables {
  params: StopAIAgentTaskPathParams;
  body: StopAIAgentTaskRequest;
  options?: RiidoRequestOptions;
}

/**
 * task thread의 stop action으로 AI agent 작업을 중단합니다
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function stopAIAgentTaskMutationKey(): readonly unknown[] {
  return ["stopAIAgentTask"] as const;
}

/**
 * task thread의 stop action으로 AI agent 작업을 중단합니다
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function stopAIAgentTaskMutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AIAgentTaskActionResponse, StopAIAgentTaskMutationVariables> = {}) {
  return {
    ...options,
    mutationKey: stopAIAgentTaskMutationKey(),
    mutationFn: (variables: StopAIAgentTaskMutationVariables) => stopAIAgentTask(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * active stream link가 있을 때만 이어서 연결할 수 있도록 AI Agent task thread 목록을 조회합니다
 * 경로 파라미터입니다.
 */
export interface ListAIAgentTaskThreadsPathParams {
  task_id: string;
}

/**
 * active stream link가 있을 때만 이어서 연결할 수 있도록 AI Agent task thread 목록을 조회합니다
 */
export async function listAIAgentTaskThreads(config: RiidoClientConfig, params: ListAIAgentTaskThreadsPathParams, options: RiidoRequestOptions = {}): Promise<AIAgentTaskThreadCollectionResponse> {
  const path = `/v1/client/ai-agent/tasks/${params.task_id}/threads`;
  return riidoRequest<AIAgentTaskThreadCollectionResponse>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * active stream link가 있을 때만 이어서 연결할 수 있도록 AI Agent task thread 목록을 조회합니다
 * cache tag: `aiAgent.tasks.threads`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function listAIAgentTaskThreadsQueryKeyRoot(): readonly unknown[] {
  return ["aiAgent.tasks.threads"] as const;
}

/**
 * active stream link가 있을 때만 이어서 연결할 수 있도록 AI Agent task thread 목록을 조회합니다
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function listAIAgentTaskThreadsQueryKey(params: ListAIAgentTaskThreadsPathParams): readonly unknown[] {
  return [...listAIAgentTaskThreadsQueryKeyRoot(), params] as const;
}

/**
 * active stream link가 있을 때만 이어서 연결할 수 있도록 AI Agent task thread 목록을 조회합니다
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function listAIAgentTaskThreadsQueryOptions(config: RiidoClientConfig, params: ListAIAgentTaskThreadsPathParams, options: RiidoQueryOptions<AIAgentTaskThreadCollectionResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: listAIAgentTaskThreadsQueryKey(params),
    queryFn: () => listAIAgentTaskThreads(config, params, { signal }),
  };
}

/**
 * task thread message로 AI agent에게 다음 작업 지시를 전달합니다
 * 경로 파라미터입니다.
 */
export interface CreateAIAgentTaskThreadMessagePathParams {
  task_id: string;
  thread_id: string;
}

/**
 * task thread message로 AI agent에게 다음 작업 지시를 전달합니다
 */
export async function createAIAgentTaskThreadMessage(config: RiidoClientConfig, params: CreateAIAgentTaskThreadMessagePathParams, body: CreateAIAgentTaskThreadMessageRequest, options: RiidoRequestOptions = {}): Promise<AIAgentTaskActionResponse> {
  const path = `/v1/client/ai-agent/tasks/${params.task_id}/threads/${params.thread_id}/messages`;
  return riidoRequest<AIAgentTaskActionResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * task thread message로 AI agent에게 다음 작업 지시를 전달합니다
 * mutation 함수에 전달하는 변수입니다.
 */
export interface CreateAIAgentTaskThreadMessageMutationVariables {
  params: CreateAIAgentTaskThreadMessagePathParams;
  body: CreateAIAgentTaskThreadMessageRequest;
  options?: RiidoRequestOptions;
}

/**
 * task thread message로 AI agent에게 다음 작업 지시를 전달합니다
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function createAIAgentTaskThreadMessageMutationKey(): readonly unknown[] {
  return ["createAIAgentTaskThreadMessage"] as const;
}

/**
 * task thread message로 AI agent에게 다음 작업 지시를 전달합니다
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function createAIAgentTaskThreadMessageMutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AIAgentTaskActionResponse, CreateAIAgentTaskThreadMessageMutationVariables> = {}) {
  return {
    ...options,
    mutationKey: createAIAgentTaskThreadMessageMutationKey(),
    mutationFn: (variables: CreateAIAgentTaskThreadMessageMutationVariables) => createAIAgentTaskThreadMessage(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * Figma agent 추가 화면에서 AI agent 설정을 생성합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface CreateAIAgentV2PathParams {
  workspace_id: string;
}

/**
 * Figma agent 추가 화면에서 AI agent 설정을 생성합니다 (v2 workspace-scoped)
 */
export async function createAIAgentV2(config: RiidoClientConfig, params: CreateAIAgentV2PathParams, body: CreateAgentConfigurationRequest, options: RiidoRequestOptions = {}): Promise<AgentClientRecordResponseV2> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/agents`;
  return riidoRequest<AgentClientRecordResponseV2>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * Figma agent 추가 화면에서 AI agent 설정을 생성합니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface CreateAIAgentV2MutationVariables {
  params: CreateAIAgentV2PathParams;
  body: CreateAgentConfigurationRequest;
  options?: RiidoRequestOptions;
}

/**
 * Figma agent 추가 화면에서 AI agent 설정을 생성합니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function createAIAgentV2MutationKey(): readonly unknown[] {
  return ["createAIAgentV2"] as const;
}

/**
 * Figma agent 추가 화면에서 AI agent 설정을 생성합니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function createAIAgentV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AgentClientRecordResponseV2, CreateAIAgentV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: createAIAgentV2MutationKey(),
    mutationFn: (variables: CreateAIAgentV2MutationVariables) => createAIAgentV2(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * agent를 삭제하고 queued/running assignment를 강제로 정리합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface DeleteAIAgentV2PathParams {
  workspace_id: string;
  agent_id: string;
}

/**
 * agent를 삭제하고 queued/running assignment를 강제로 정리합니다 (v2 workspace-scoped)
 */
export async function deleteAIAgentV2(config: RiidoClientConfig, params: DeleteAIAgentV2PathParams, options: RiidoRequestOptions = {}): Promise<DeleteAgentResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/agents/${params.agent_id}`;
  return riidoRequest<DeleteAgentResponse>(config, path, { method: 'DELETE', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * agent를 삭제하고 queued/running assignment를 강제로 정리합니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface DeleteAIAgentV2MutationVariables {
  params: DeleteAIAgentV2PathParams;
  options?: RiidoRequestOptions;
}

/**
 * agent를 삭제하고 queued/running assignment를 강제로 정리합니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function deleteAIAgentV2MutationKey(): readonly unknown[] {
  return ["deleteAIAgentV2"] as const;
}

/**
 * agent를 삭제하고 queued/running assignment를 강제로 정리합니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function deleteAIAgentV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<DeleteAgentResponse, DeleteAIAgentV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: deleteAIAgentV2MutationKey(),
    mutationFn: (variables: DeleteAIAgentV2MutationVariables) => deleteAIAgentV2(config, variables.params, variables.options ?? {}),
  };
}

/**
 * 할당된 task가 없을 때 agent 표시/설정 필드를 수정합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface UpdateAIAgentConfigurationV2PathParams {
  workspace_id: string;
  agent_id: string;
}

/**
 * 할당된 task가 없을 때 agent 표시/설정 필드를 수정합니다 (v2 workspace-scoped)
 */
export async function updateAIAgentConfigurationV2(config: RiidoClientConfig, params: UpdateAIAgentConfigurationV2PathParams, body: UpdateAgentConfigurationRequest, options: RiidoRequestOptions = {}): Promise<AgentClientRecordResponseV2> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/agents/${params.agent_id}`;
  return riidoRequest<AgentClientRecordResponseV2>(config, path, { method: 'PATCH', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * 할당된 task가 없을 때 agent 표시/설정 필드를 수정합니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface UpdateAIAgentConfigurationV2MutationVariables {
  params: UpdateAIAgentConfigurationV2PathParams;
  body: UpdateAgentConfigurationRequest;
  options?: RiidoRequestOptions;
}

/**
 * 할당된 task가 없을 때 agent 표시/설정 필드를 수정합니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function updateAIAgentConfigurationV2MutationKey(): readonly unknown[] {
  return ["updateAIAgentConfigurationV2"] as const;
}

/**
 * 할당된 task가 없을 때 agent 표시/설정 필드를 수정합니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function updateAIAgentConfigurationV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AgentClientRecordResponseV2, UpdateAIAgentConfigurationV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: updateAIAgentConfigurationV2MutationKey(),
    mutationFn: (variables: UpdateAIAgentConfigurationV2MutationVariables) => updateAIAgentConfigurationV2(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 상세를 조회합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface GetAIAgentDaemonV2PathParams {
  workspace_id: string;
  agent_id: string;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 상세를 조회합니다 (v2 workspace-scoped)
 */
export async function getAIAgentDaemonV2(config: RiidoClientConfig, params: GetAIAgentDaemonV2PathParams, options: RiidoRequestOptions = {}): Promise<DeviceDaemonDetailResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/agents/${params.agent_id}/daemon`;
  return riidoRequest<DeviceDaemonDetailResponse>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 상세를 조회합니다 (v2 workspace-scoped)
 * cache tag: `v2.aiAgent.agents.daemon`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function getAIAgentDaemonV2QueryKeyRoot(): readonly unknown[] {
  return ["v2.aiAgent.agents.daemon"] as const;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 상세를 조회합니다 (v2 workspace-scoped)
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function getAIAgentDaemonV2QueryKey(params: GetAIAgentDaemonV2PathParams): readonly unknown[] {
  return [...getAIAgentDaemonV2QueryKeyRoot(), params] as const;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 상세를 조회합니다 (v2 workspace-scoped)
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function getAIAgentDaemonV2QueryOptions(config: RiidoClientConfig, params: GetAIAgentDaemonV2PathParams, options: RiidoQueryOptions<DeviceDaemonDetailResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: getAIAgentDaemonV2QueryKey(params),
    queryFn: () => getAIAgentDaemonV2(config, params, { signal }),
  };
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 재시작을 요청합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface RestartAIAgentDaemonV2PathParams {
  workspace_id: string;
  agent_id: string;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 재시작을 요청합니다 (v2 workspace-scoped)
 */
export async function restartAIAgentDaemonV2(config: RiidoClientConfig, params: RestartAIAgentDaemonV2PathParams, body: ControlDeviceDaemonRequest, options: RiidoRequestOptions = {}): Promise<DeviceDaemonCommandResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/agents/${params.agent_id}/daemon/restart`;
  return riidoRequest<DeviceDaemonCommandResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 재시작을 요청합니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface RestartAIAgentDaemonV2MutationVariables {
  params: RestartAIAgentDaemonV2PathParams;
  body: ControlDeviceDaemonRequest;
  options?: RiidoRequestOptions;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 재시작을 요청합니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function restartAIAgentDaemonV2MutationKey(): readonly unknown[] {
  return ["restartAIAgentDaemonV2"] as const;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 재시작을 요청합니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function restartAIAgentDaemonV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<DeviceDaemonCommandResponse, RestartAIAgentDaemonV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: restartAIAgentDaemonV2MutationKey(),
    mutationFn: (variables: RestartAIAgentDaemonV2MutationVariables) => restartAIAgentDaemonV2(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 시작을 요청합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface StartAIAgentDaemonV2PathParams {
  workspace_id: string;
  agent_id: string;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 시작을 요청합니다 (v2 workspace-scoped)
 */
export async function startAIAgentDaemonV2(config: RiidoClientConfig, params: StartAIAgentDaemonV2PathParams, body: ControlDeviceDaemonRequest, options: RiidoRequestOptions = {}): Promise<DeviceDaemonCommandResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/agents/${params.agent_id}/daemon/start`;
  return riidoRequest<DeviceDaemonCommandResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 시작을 요청합니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface StartAIAgentDaemonV2MutationVariables {
  params: StartAIAgentDaemonV2PathParams;
  body: ControlDeviceDaemonRequest;
  options?: RiidoRequestOptions;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 시작을 요청합니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function startAIAgentDaemonV2MutationKey(): readonly unknown[] {
  return ["startAIAgentDaemonV2"] as const;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 시작을 요청합니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function startAIAgentDaemonV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<DeviceDaemonCommandResponse, StartAIAgentDaemonV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: startAIAgentDaemonV2MutationKey(),
    mutationFn: (variables: StartAIAgentDaemonV2MutationVariables) => startAIAgentDaemonV2(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 중지를 요청합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface StopAIAgentDaemonV2PathParams {
  workspace_id: string;
  agent_id: string;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 중지를 요청합니다 (v2 workspace-scoped)
 */
export async function stopAIAgentDaemonV2(config: RiidoClientConfig, params: StopAIAgentDaemonV2PathParams, body: ControlDeviceDaemonRequest, options: RiidoRequestOptions = {}): Promise<DeviceDaemonCommandResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/agents/${params.agent_id}/daemon/stop`;
  return riidoRequest<DeviceDaemonCommandResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 중지를 요청합니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface StopAIAgentDaemonV2MutationVariables {
  params: StopAIAgentDaemonV2PathParams;
  body: ControlDeviceDaemonRequest;
  options?: RiidoRequestOptions;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 중지를 요청합니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function stopAIAgentDaemonV2MutationKey(): readonly unknown[] {
  return ["stopAIAgentDaemonV2"] as const;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 중지를 요청합니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function stopAIAgentDaemonV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<DeviceDaemonCommandResponse, StopAIAgentDaemonV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: stopAIAgentDaemonV2MutationKey(),
    mutationFn: (variables: StopAIAgentDaemonV2MutationVariables) => stopAIAgentDaemonV2(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * 에이전트 현재 작업·큐·실행 기록·활동을 조회합니다.
 * 경로 파라미터입니다.
 */
export interface GetAgentDashboardV2PathParams {
  workspace_id: string;
  agent_id: string;
  page?: number;
  section?: string;
}

/**
 * 에이전트 현재 작업·큐·실행 기록·활동을 조회합니다.
 */
export async function getAgentDashboardV2(config: RiidoClientConfig, params: GetAgentDashboardV2PathParams, options: RiidoRequestOptions = {}): Promise<AgentDashboardResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/agents/${params.agent_id}/dashboard`;
  const query = new URLSearchParams();
  if (params.page !== undefined) query.set("page", String(params.page));
  if (params.section !== undefined) query.set("section", String(params.section));
  const requestPath = query.size ? `${path}?${query.toString()}` : path;
  return riidoRequest<AgentDashboardResponse>(config, requestPath, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * 에이전트 현재 작업·큐·실행 기록·활동을 조회합니다.
 * cache tag: `v2.agents.dashboard`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function getAgentDashboardV2QueryKeyRoot(): readonly unknown[] {
  return ["v2.agents.dashboard"] as const;
}

/**
 * 에이전트 현재 작업·큐·실행 기록·활동을 조회합니다.
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function getAgentDashboardV2QueryKey(params: GetAgentDashboardV2PathParams): readonly unknown[] {
  return [...getAgentDashboardV2QueryKeyRoot(), params] as const;
}

/**
 * 에이전트 현재 작업·큐·실행 기록·활동을 조회합니다.
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function getAgentDashboardV2QueryOptions(config: RiidoClientConfig, params: GetAgentDashboardV2PathParams, options: RiidoQueryOptions<AgentDashboardResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: getAgentDashboardV2QueryKey(params),
    queryFn: () => getAgentDashboardV2(config, params, { signal }),
  };
}

/**
 * client control 활성화 전에 agent 수정 가능 여부를 조회합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface GetAIAgentEditabilityV2PathParams {
  workspace_id: string;
  agent_id: string;
}

/**
 * client control 활성화 전에 agent 수정 가능 여부를 조회합니다 (v2 workspace-scoped)
 */
export async function getAIAgentEditabilityV2(config: RiidoClientConfig, params: GetAIAgentEditabilityV2PathParams, options: RiidoRequestOptions = {}): Promise<AgentEditabilityResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/agents/${params.agent_id}/editability`;
  return riidoRequest<AgentEditabilityResponse>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * client control 활성화 전에 agent 수정 가능 여부를 조회합니다 (v2 workspace-scoped)
 * cache tag: `v2.aiAgent.agents.editability`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function getAIAgentEditabilityV2QueryKeyRoot(): readonly unknown[] {
  return ["v2.aiAgent.agents.editability"] as const;
}

/**
 * client control 활성화 전에 agent 수정 가능 여부를 조회합니다 (v2 workspace-scoped)
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function getAIAgentEditabilityV2QueryKey(params: GetAIAgentEditabilityV2PathParams): readonly unknown[] {
  return [...getAIAgentEditabilityV2QueryKeyRoot(), params] as const;
}

/**
 * client control 활성화 전에 agent 수정 가능 여부를 조회합니다 (v2 workspace-scoped)
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function getAIAgentEditabilityV2QueryOptions(config: RiidoClientConfig, params: GetAIAgentEditabilityV2PathParams, options: RiidoQueryOptions<AgentEditabilityResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: getAIAgentEditabilityV2QueryKey(params),
    queryFn: () => getAIAgentEditabilityV2(config, params, { signal }),
  };
}

/**
 * web 또는 desktop webview client의 AI Agent 설정/온보딩 초기 데이터와 v2.aiAgent.bootstrap.agents[] agent list를 조회합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface GetAIAgentClientBootstrapV2PathParams {
  workspace_id: string;
}

/**
 * web 또는 desktop webview client의 AI Agent 설정/온보딩 초기 데이터와 v2.aiAgent.bootstrap.agents[] agent list를 조회합니다 (v2 workspace-scoped)
 */
export async function getAIAgentClientBootstrapV2(config: RiidoClientConfig, params: GetAIAgentClientBootstrapV2PathParams, options: RiidoRequestOptions = {}): Promise<ClientBootstrapResponseV2> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/bootstrap`;
  return riidoRequest<ClientBootstrapResponseV2>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * web 또는 desktop webview client의 AI Agent 설정/온보딩 초기 데이터와 v2.aiAgent.bootstrap.agents[] agent list를 조회합니다 (v2 workspace-scoped)
 * cache tag: `v2.aiAgent.bootstrap`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function getAIAgentClientBootstrapV2QueryKeyRoot(): readonly unknown[] {
  return ["v2.aiAgent.bootstrap"] as const;
}

/**
 * web 또는 desktop webview client의 AI Agent 설정/온보딩 초기 데이터와 v2.aiAgent.bootstrap.agents[] agent list를 조회합니다 (v2 workspace-scoped)
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function getAIAgentClientBootstrapV2QueryKey(params: GetAIAgentClientBootstrapV2PathParams): readonly unknown[] {
  return [...getAIAgentClientBootstrapV2QueryKeyRoot(), params] as const;
}

/**
 * web 또는 desktop webview client의 AI Agent 설정/온보딩 초기 데이터와 v2.aiAgent.bootstrap.agents[] agent list를 조회합니다 (v2 workspace-scoped)
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function getAIAgentClientBootstrapV2QueryOptions(config: RiidoClientConfig, params: GetAIAgentClientBootstrapV2PathParams, options: RiidoQueryOptions<ClientBootstrapResponseV2> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: getAIAgentClientBootstrapV2QueryKey(params),
    queryFn: () => getAIAgentClientBootstrapV2(config, params, { signal }),
  };
}

/**
 * 같은 계정의 데스크톱 앱 마지막 접속 시각을 조회합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface GetAIAgentDesktopPresenceV2PathParams {
  workspace_id: string;
}

/**
 * 같은 계정의 데스크톱 앱 마지막 접속 시각을 조회합니다 (v2 workspace-scoped)
 */
export async function getAIAgentDesktopPresenceV2(config: RiidoClientConfig, params: GetAIAgentDesktopPresenceV2PathParams, options: RiidoRequestOptions = {}): Promise<AIAgentDesktopPresenceResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/desktop-presence`;
  return riidoRequest<AIAgentDesktopPresenceResponse>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * 같은 계정의 데스크톱 앱 마지막 접속 시각을 조회합니다 (v2 workspace-scoped)
 * cache tag: `v2.aiAgent.desktopPresence`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function getAIAgentDesktopPresenceV2QueryKeyRoot(): readonly unknown[] {
  return ["v2.aiAgent.desktopPresence"] as const;
}

/**
 * 같은 계정의 데스크톱 앱 마지막 접속 시각을 조회합니다 (v2 workspace-scoped)
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function getAIAgentDesktopPresenceV2QueryKey(params: GetAIAgentDesktopPresenceV2PathParams): readonly unknown[] {
  return [...getAIAgentDesktopPresenceV2QueryKeyRoot(), params] as const;
}

/**
 * 같은 계정의 데스크톱 앱 마지막 접속 시각을 조회합니다 (v2 workspace-scoped)
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function getAIAgentDesktopPresenceV2QueryOptions(config: RiidoClientConfig, params: GetAIAgentDesktopPresenceV2PathParams, options: RiidoQueryOptions<AIAgentDesktopPresenceResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: getAIAgentDesktopPresenceV2QueryKey(params),
    queryFn: () => getAIAgentDesktopPresenceV2(config, params, { signal }),
  };
}

/**
 * 권한이 확인된 principal의 device runtime 상태를 조회합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface ListAIAgentDeviceRuntimesV2PathParams {
  workspace_id: string;
}

/**
 * 권한이 확인된 principal의 device runtime 상태를 조회합니다 (v2 workspace-scoped)
 */
export async function listAIAgentDeviceRuntimesV2(config: RiidoClientConfig, params: ListAIAgentDeviceRuntimesV2PathParams, options: RiidoRequestOptions = {}): Promise<DeviceRuntimeListResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/devices`;
  return riidoRequest<DeviceRuntimeListResponse>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * 권한이 확인된 principal의 device runtime 상태를 조회합니다 (v2 workspace-scoped)
 * cache tag: `v2.aiAgent.devices.runtimes`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function listAIAgentDeviceRuntimesV2QueryKeyRoot(): readonly unknown[] {
  return ["v2.aiAgent.devices.runtimes"] as const;
}

/**
 * 권한이 확인된 principal의 device runtime 상태를 조회합니다 (v2 workspace-scoped)
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function listAIAgentDeviceRuntimesV2QueryKey(params: ListAIAgentDeviceRuntimesV2PathParams): readonly unknown[] {
  return [...listAIAgentDeviceRuntimesV2QueryKeyRoot(), params] as const;
}

/**
 * 권한이 확인된 principal의 device runtime 상태를 조회합니다 (v2 workspace-scoped)
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function listAIAgentDeviceRuntimesV2QueryOptions(config: RiidoClientConfig, params: ListAIAgentDeviceRuntimesV2PathParams, options: RiidoQueryOptions<DeviceRuntimeListResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: listAIAgentDeviceRuntimesV2QueryKey(params),
    queryFn: () => listAIAgentDeviceRuntimesV2(config, params, { signal }),
  };
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 상세를 조회합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface GetAIAgentDeviceDaemonV2PathParams {
  workspace_id: string;
  device_id: string;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 상세를 조회합니다 (v2 workspace-scoped)
 */
export async function getAIAgentDeviceDaemonV2(config: RiidoClientConfig, params: GetAIAgentDeviceDaemonV2PathParams, options: RiidoRequestOptions = {}): Promise<DeviceDaemonDetailResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/devices/${params.device_id}/daemon`;
  return riidoRequest<DeviceDaemonDetailResponse>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 상세를 조회합니다 (v2 workspace-scoped)
 * cache tag: `v2.aiAgent.devices.daemon`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function getAIAgentDeviceDaemonV2QueryKeyRoot(): readonly unknown[] {
  return ["v2.aiAgent.devices.daemon"] as const;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 상세를 조회합니다 (v2 workspace-scoped)
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function getAIAgentDeviceDaemonV2QueryKey(params: GetAIAgentDeviceDaemonV2PathParams): readonly unknown[] {
  return [...getAIAgentDeviceDaemonV2QueryKeyRoot(), params] as const;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 상세를 조회합니다 (v2 workspace-scoped)
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function getAIAgentDeviceDaemonV2QueryOptions(config: RiidoClientConfig, params: GetAIAgentDeviceDaemonV2PathParams, options: RiidoQueryOptions<DeviceDaemonDetailResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: getAIAgentDeviceDaemonV2QueryKey(params),
    queryFn: () => getAIAgentDeviceDaemonV2(config, params, { signal }),
  };
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 재시작을 요청합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface RestartAIAgentDeviceDaemonV2PathParams {
  workspace_id: string;
  device_id: string;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 재시작을 요청합니다 (v2 workspace-scoped)
 */
export async function restartAIAgentDeviceDaemonV2(config: RiidoClientConfig, params: RestartAIAgentDeviceDaemonV2PathParams, body: ControlDeviceDaemonRequest, options: RiidoRequestOptions = {}): Promise<DeviceDaemonCommandResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/devices/${params.device_id}/daemon/restart`;
  return riidoRequest<DeviceDaemonCommandResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 재시작을 요청합니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface RestartAIAgentDeviceDaemonV2MutationVariables {
  params: RestartAIAgentDeviceDaemonV2PathParams;
  body: ControlDeviceDaemonRequest;
  options?: RiidoRequestOptions;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 재시작을 요청합니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function restartAIAgentDeviceDaemonV2MutationKey(): readonly unknown[] {
  return ["restartAIAgentDeviceDaemonV2"] as const;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 재시작을 요청합니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function restartAIAgentDeviceDaemonV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<DeviceDaemonCommandResponse, RestartAIAgentDeviceDaemonV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: restartAIAgentDeviceDaemonV2MutationKey(),
    mutationFn: (variables: RestartAIAgentDeviceDaemonV2MutationVariables) => restartAIAgentDeviceDaemonV2(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 시작을 요청합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface StartAIAgentDeviceDaemonV2PathParams {
  workspace_id: string;
  device_id: string;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 시작을 요청합니다 (v2 workspace-scoped)
 */
export async function startAIAgentDeviceDaemonV2(config: RiidoClientConfig, params: StartAIAgentDeviceDaemonV2PathParams, body: ControlDeviceDaemonRequest, options: RiidoRequestOptions = {}): Promise<DeviceDaemonCommandResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/devices/${params.device_id}/daemon/start`;
  return riidoRequest<DeviceDaemonCommandResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 시작을 요청합니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface StartAIAgentDeviceDaemonV2MutationVariables {
  params: StartAIAgentDeviceDaemonV2PathParams;
  body: ControlDeviceDaemonRequest;
  options?: RiidoRequestOptions;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 시작을 요청합니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function startAIAgentDeviceDaemonV2MutationKey(): readonly unknown[] {
  return ["startAIAgentDeviceDaemonV2"] as const;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 시작을 요청합니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function startAIAgentDeviceDaemonV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<DeviceDaemonCommandResponse, StartAIAgentDeviceDaemonV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: startAIAgentDeviceDaemonV2MutationKey(),
    mutationFn: (variables: StartAIAgentDeviceDaemonV2MutationVariables) => startAIAgentDeviceDaemonV2(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 중지를 요청합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface StopAIAgentDeviceDaemonV2PathParams {
  workspace_id: string;
  device_id: string;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 중지를 요청합니다 (v2 workspace-scoped)
 */
export async function stopAIAgentDeviceDaemonV2(config: RiidoClientConfig, params: StopAIAgentDeviceDaemonV2PathParams, body: ControlDeviceDaemonRequest, options: RiidoRequestOptions = {}): Promise<DeviceDaemonCommandResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/devices/${params.device_id}/daemon/stop`;
  return riidoRequest<DeviceDaemonCommandResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 중지를 요청합니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface StopAIAgentDeviceDaemonV2MutationVariables {
  params: StopAIAgentDeviceDaemonV2PathParams;
  body: ControlDeviceDaemonRequest;
  options?: RiidoRequestOptions;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 중지를 요청합니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function stopAIAgentDeviceDaemonV2MutationKey(): readonly unknown[] {
  return ["stopAIAgentDeviceDaemonV2"] as const;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 중지를 요청합니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function stopAIAgentDeviceDaemonV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<DeviceDaemonCommandResponse, StopAIAgentDeviceDaemonV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: stopAIAgentDeviceDaemonV2MutationKey(),
    mutationFn: (variables: StopAIAgentDeviceDaemonV2MutationVariables) => stopAIAgentDeviceDaemonV2(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 목록을 조회합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface ListAIAgentDeviceDaemonsV2PathParams {
  workspace_id: string;
  device_id: string;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 목록을 조회합니다 (v2 workspace-scoped)
 */
export async function listAIAgentDeviceDaemonsV2(config: RiidoClientConfig, params: ListAIAgentDeviceDaemonsV2PathParams, options: RiidoRequestOptions = {}): Promise<DeviceDaemonListResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/devices/${params.device_id}/daemons`;
  return riidoRequest<DeviceDaemonListResponse>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 목록을 조회합니다 (v2 workspace-scoped)
 * cache tag: `v2.aiAgent.devices.daemons`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function listAIAgentDeviceDaemonsV2QueryKeyRoot(): readonly unknown[] {
  return ["v2.aiAgent.devices.daemons"] as const;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 목록을 조회합니다 (v2 workspace-scoped)
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function listAIAgentDeviceDaemonsV2QueryKey(params: ListAIAgentDeviceDaemonsV2PathParams): readonly unknown[] {
  return [...listAIAgentDeviceDaemonsV2QueryKeyRoot(), params] as const;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 목록을 조회합니다 (v2 workspace-scoped)
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function listAIAgentDeviceDaemonsV2QueryOptions(config: RiidoClientConfig, params: ListAIAgentDeviceDaemonsV2PathParams, options: RiidoQueryOptions<DeviceDaemonListResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: listAIAgentDeviceDaemonsV2QueryKey(params),
    queryFn: () => listAIAgentDeviceDaemonsV2(config, params, { signal }),
  };
}

/**
 * editability, work status, runtime snapshot, task-thread progress에 대한 AI Agent client update를 스트리밍합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface StreamAIAgentClientEventsV2PathParams {
  workspace_id: string;
  dashboard_agent_id?: string;
  sync?: string;
}

/**
 * editability, work status, runtime snapshot, task-thread progress에 대한 AI Agent client update를 스트리밍합니다 (v2 workspace-scoped)
 */
export async function streamAIAgentClientEventsV2(config: RiidoClientConfig, params: StreamAIAgentClientEventsV2PathParams, options: RiidoRequestOptions = {}): Promise<Response> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/events`;
  const query = new URLSearchParams();
  if (params.dashboard_agent_id !== undefined) query.set("dashboard_agent_id", String(params.dashboard_agent_id));
  if (params.sync !== undefined) query.set("sync", String(params.sync));
  const requestPath = query.size ? `${path}?${query.toString()}` : path;
  return riidoRawRequest(config, requestPath, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * editability, work status, runtime snapshot, task-thread progress에 대한 AI Agent client update를 스트리밍합니다 (v2 workspace-scoped)
 * cache tag: `v2.aiAgent.events.stream`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function streamAIAgentClientEventsV2QueryKeyRoot(): readonly unknown[] {
  return ["v2.aiAgent.events.stream"] as const;
}

/**
 * editability, work status, runtime snapshot, task-thread progress에 대한 AI Agent client update를 스트리밍합니다 (v2 workspace-scoped)
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function streamAIAgentClientEventsV2QueryKey(params: StreamAIAgentClientEventsV2PathParams): readonly unknown[] {
  return [...streamAIAgentClientEventsV2QueryKeyRoot(), params] as const;
}

/**
 * editability, work status, runtime snapshot, task-thread progress에 대한 AI Agent client update를 스트리밍합니다 (v2 workspace-scoped)
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function streamAIAgentClientEventsV2QueryOptions(config: RiidoClientConfig, params: StreamAIAgentClientEventsV2PathParams, options: RiidoQueryOptions<Response> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: streamAIAgentClientEventsV2QueryKey(params),
    queryFn: () => streamAIAgentClientEventsV2(config, params, { signal }),
  };
}

/**
 * AI Agent 온보딩에서 사용할 서버 제공 fixture 목록을 조회합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface ListAIAgentOnboardingFixturesV2PathParams {
  workspace_id: string;
}

/**
 * AI Agent 온보딩에서 사용할 서버 제공 fixture 목록을 조회합니다 (v2 workspace-scoped)
 */
export async function listAIAgentOnboardingFixturesV2(config: RiidoClientConfig, params: ListAIAgentOnboardingFixturesV2PathParams, options: RiidoRequestOptions = {}): Promise<AgentOnboardingFixtureListResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/onboarding/fixtures`;
  return riidoRequest<AgentOnboardingFixtureListResponse>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * AI Agent 온보딩에서 사용할 서버 제공 fixture 목록을 조회합니다 (v2 workspace-scoped)
 * cache tag: `v2.aiAgent.onboarding.fixtures`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function listAIAgentOnboardingFixturesV2QueryKeyRoot(): readonly unknown[] {
  return ["v2.aiAgent.onboarding.fixtures"] as const;
}

/**
 * AI Agent 온보딩에서 사용할 서버 제공 fixture 목록을 조회합니다 (v2 workspace-scoped)
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function listAIAgentOnboardingFixturesV2QueryKey(params: ListAIAgentOnboardingFixturesV2PathParams): readonly unknown[] {
  return [...listAIAgentOnboardingFixturesV2QueryKeyRoot(), params] as const;
}

/**
 * AI Agent 온보딩에서 사용할 서버 제공 fixture 목록을 조회합니다 (v2 workspace-scoped)
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function listAIAgentOnboardingFixturesV2QueryOptions(config: RiidoClientConfig, params: ListAIAgentOnboardingFixturesV2PathParams, options: RiidoQueryOptions<AgentOnboardingFixtureListResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: listAIAgentOnboardingFixturesV2QueryKey(params),
    queryFn: () => listAIAgentOnboardingFixturesV2(config, params, { signal }),
  };
}

/**
 * 선택한 onboarding fixture를 기준으로 일반 AI agent를 생성합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface CreateAIAgentFromOnboardingFixtureV2PathParams {
  workspace_id: string;
  fixture_id: string;
}

/**
 * 선택한 onboarding fixture를 기준으로 일반 AI agent를 생성합니다 (v2 workspace-scoped)
 */
export async function createAIAgentFromOnboardingFixtureV2(config: RiidoClientConfig, params: CreateAIAgentFromOnboardingFixtureV2PathParams, body: CreateOnboardingAgentRequest, options: RiidoRequestOptions = {}): Promise<AgentClientRecordResponseV2> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/onboarding/fixtures/${params.fixture_id}/agents`;
  return riidoRequest<AgentClientRecordResponseV2>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * 선택한 onboarding fixture를 기준으로 일반 AI agent를 생성합니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface CreateAIAgentFromOnboardingFixtureV2MutationVariables {
  params: CreateAIAgentFromOnboardingFixtureV2PathParams;
  body: CreateOnboardingAgentRequest;
  options?: RiidoRequestOptions;
}

/**
 * 선택한 onboarding fixture를 기준으로 일반 AI agent를 생성합니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function createAIAgentFromOnboardingFixtureV2MutationKey(): readonly unknown[] {
  return ["createAIAgentFromOnboardingFixtureV2"] as const;
}

/**
 * 선택한 onboarding fixture를 기준으로 일반 AI agent를 생성합니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function createAIAgentFromOnboardingFixtureV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AgentClientRecordResponseV2, CreateAIAgentFromOnboardingFixtureV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: createAIAgentFromOnboardingFixtureV2MutationKey(),
    mutationFn: (variables: CreateAIAgentFromOnboardingFixtureV2MutationVariables) => createAIAgentFromOnboardingFixtureV2(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * AI agent 프로필 썸네일 업로드 intent를 발급합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface CreateAIAgentProfileThumbnailUploadV2PathParams {
  workspace_id: string;
}

/**
 * AI agent 프로필 썸네일 업로드 intent를 발급합니다 (v2 workspace-scoped)
 */
export async function createAIAgentProfileThumbnailUploadV2(config: RiidoClientConfig, params: CreateAIAgentProfileThumbnailUploadV2PathParams, body: CreateAgentProfileThumbnailUploadRequest, options: RiidoRequestOptions = {}): Promise<AgentProfileThumbnailUploadResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/profile-thumbnails/uploads`;
  return riidoRequest<AgentProfileThumbnailUploadResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * AI agent 프로필 썸네일 업로드 intent를 발급합니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface CreateAIAgentProfileThumbnailUploadV2MutationVariables {
  params: CreateAIAgentProfileThumbnailUploadV2PathParams;
  body: CreateAgentProfileThumbnailUploadRequest;
  options?: RiidoRequestOptions;
}

/**
 * AI agent 프로필 썸네일 업로드 intent를 발급합니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function createAIAgentProfileThumbnailUploadV2MutationKey(): readonly unknown[] {
  return ["createAIAgentProfileThumbnailUploadV2"] as const;
}

/**
 * AI agent 프로필 썸네일 업로드 intent를 발급합니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function createAIAgentProfileThumbnailUploadV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AgentProfileThumbnailUploadResponse, CreateAIAgentProfileThumbnailUploadV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: createAIAgentProfileThumbnailUploadV2MutationKey(),
    mutationFn: (variables: CreateAIAgentProfileThumbnailUploadV2MutationVariables) => createAIAgentProfileThumbnailUploadV2(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * 실행에서 읽은 자료 기록을 현재 viewer 권한으로 조회합니다.
 * 경로 파라미터입니다.
 */
export interface ListAIAgentRunReadsV2PathParams {
  workspace_id: string;
  run_id: string;
  page?: number;
}

/**
 * 실행에서 읽은 자료 기록을 현재 viewer 권한으로 조회합니다.
 */
export async function listAIAgentRunReadsV2(config: RiidoClientConfig, params: ListAIAgentRunReadsV2PathParams, options: RiidoRequestOptions = {}): Promise<AIAgentRunReadsResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/runs/${params.run_id}/reads`;
  const query = new URLSearchParams();
  if (params.page !== undefined) query.set("page", String(params.page));
  const requestPath = query.size ? `${path}?${query.toString()}` : path;
  return riidoRequest<AIAgentRunReadsResponse>(config, requestPath, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * 실행에서 읽은 자료 기록을 현재 viewer 권한으로 조회합니다.
 * cache tag: `v2.runs.reads`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function listAIAgentRunReadsV2QueryKeyRoot(): readonly unknown[] {
  return ["v2.runs.reads"] as const;
}

/**
 * 실행에서 읽은 자료 기록을 현재 viewer 권한으로 조회합니다.
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function listAIAgentRunReadsV2QueryKey(params: ListAIAgentRunReadsV2PathParams): readonly unknown[] {
  return [...listAIAgentRunReadsV2QueryKeyRoot(), params] as const;
}

/**
 * 실행에서 읽은 자료 기록을 현재 viewer 권한으로 조회합니다.
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function listAIAgentRunReadsV2QueryOptions(config: RiidoClientConfig, params: ListAIAgentRunReadsV2PathParams, options: RiidoQueryOptions<AIAgentRunReadsResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: listAIAgentRunReadsV2QueryKey(params),
    queryFn: () => listAIAgentRunReadsV2(config, params, { signal }),
  };
}

/**
 * workspace task/card에서 기존 active profile 힌트와 지속 Agent 참여자를 별도 맵으로 조회합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface ListWorkspaceAssignedAgentProfilesV2PathParams {
  workspace_id: string;
}

/**
 * workspace task/card에서 기존 active profile 힌트와 지속 Agent 참여자를 별도 맵으로 조회합니다 (v2 workspace-scoped)
 */
export async function listWorkspaceAssignedAgentProfilesV2(config: RiidoClientConfig, params: ListWorkspaceAssignedAgentProfilesV2PathParams, options: RiidoRequestOptions = {}): Promise<AssignedAgentProfileMapResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/tasks/assigned-agent-profiles`;
  return riidoRequest<AssignedAgentProfileMapResponse>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * workspace task/card에서 기존 active profile 힌트와 지속 Agent 참여자를 별도 맵으로 조회합니다 (v2 workspace-scoped)
 * cache tag: `v2.aiAgent.tasks.assignedAgentProfiles`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function listWorkspaceAssignedAgentProfilesV2QueryKeyRoot(): readonly unknown[] {
  return ["v2.aiAgent.tasks.assignedAgentProfiles"] as const;
}

/**
 * workspace task/card에서 기존 active profile 힌트와 지속 Agent 참여자를 별도 맵으로 조회합니다 (v2 workspace-scoped)
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function listWorkspaceAssignedAgentProfilesV2QueryKey(params: ListWorkspaceAssignedAgentProfilesV2PathParams): readonly unknown[] {
  return [...listWorkspaceAssignedAgentProfilesV2QueryKeyRoot(), params] as const;
}

/**
 * workspace task/card에서 기존 active profile 힌트와 지속 Agent 참여자를 별도 맵으로 조회합니다 (v2 workspace-scoped)
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function listWorkspaceAssignedAgentProfilesV2QueryOptions(config: RiidoClientConfig, params: ListWorkspaceAssignedAgentProfilesV2PathParams, options: RiidoQueryOptions<AssignedAgentProfileMapResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: listWorkspaceAssignedAgentProfilesV2QueryKey(params),
    queryFn: () => listWorkspaceAssignedAgentProfilesV2(config, params, { signal }),
  };
}

/**
 * task에 AI agent를 additive 방식으로 배정합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface CreateAIAgentTaskAgentAssignmentV2PathParams {
  workspace_id: string;
  task_id: string;
}

/**
 * task에 AI agent를 additive 방식으로 배정합니다 (v2 workspace-scoped)
 */
export async function createAIAgentTaskAgentAssignmentV2(config: RiidoClientConfig, params: CreateAIAgentTaskAgentAssignmentV2PathParams, body: AssignAIAgentTaskRequest, options: RiidoRequestOptions = {}): Promise<AIAgentTaskActionResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/tasks/${params.task_id}/agent-assignments`;
  return riidoRequest<AIAgentTaskActionResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * task에 AI agent를 additive 방식으로 배정합니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface CreateAIAgentTaskAgentAssignmentV2MutationVariables {
  params: CreateAIAgentTaskAgentAssignmentV2PathParams;
  body: AssignAIAgentTaskRequest;
  options?: RiidoRequestOptions;
}

/**
 * task에 AI agent를 additive 방식으로 배정합니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function createAIAgentTaskAgentAssignmentV2MutationKey(): readonly unknown[] {
  return ["createAIAgentTaskAgentAssignmentV2"] as const;
}

/**
 * task에 AI agent를 additive 방식으로 배정합니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function createAIAgentTaskAgentAssignmentV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AIAgentTaskActionResponse, CreateAIAgentTaskAgentAssignmentV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: createAIAgentTaskAgentAssignmentV2MutationKey(),
    mutationFn: (variables: CreateAIAgentTaskAgentAssignmentV2MutationVariables) => createAIAgentTaskAgentAssignmentV2(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * task의 특정 AI Agent 참여자를 제거하고 해당 Agent의 관측 active 실행을 모두 중단합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface DeleteAIAgentTaskAgentAssignmentV2PathParams {
  workspace_id: string;
  task_id: string;
  agent_id: string;
}

/**
 * task의 특정 AI Agent 참여자를 제거하고 해당 Agent의 관측 active 실행을 모두 중단합니다 (v2 workspace-scoped)
 */
export async function deleteAIAgentTaskAgentAssignmentV2(config: RiidoClientConfig, params: DeleteAIAgentTaskAgentAssignmentV2PathParams, body: DeleteAIAgentTaskAgentAssignmentRequest, options: RiidoRequestOptions = {}): Promise<AIAgentTaskActionResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/tasks/${params.task_id}/agent-assignments/${params.agent_id}`;
  return riidoRequest<AIAgentTaskActionResponse>(config, path, { method: 'DELETE', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * task의 특정 AI Agent 참여자를 제거하고 해당 Agent의 관측 active 실행을 모두 중단합니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface DeleteAIAgentTaskAgentAssignmentV2MutationVariables {
  params: DeleteAIAgentTaskAgentAssignmentV2PathParams;
  body: DeleteAIAgentTaskAgentAssignmentRequest;
  options?: RiidoRequestOptions;
}

/**
 * task의 특정 AI Agent 참여자를 제거하고 해당 Agent의 관측 active 실행을 모두 중단합니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function deleteAIAgentTaskAgentAssignmentV2MutationKey(): readonly unknown[] {
  return ["deleteAIAgentTaskAgentAssignmentV2"] as const;
}

/**
 * task의 특정 AI Agent 참여자를 제거하고 해당 Agent의 관측 active 실행을 모두 중단합니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function deleteAIAgentTaskAgentAssignmentV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AIAgentTaskActionResponse, DeleteAIAgentTaskAgentAssignmentV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: deleteAIAgentTaskAgentAssignmentV2MutationKey(),
    mutationFn: (variables: DeleteAIAgentTaskAgentAssignmentV2MutationVariables) => deleteAIAgentTaskAgentAssignmentV2(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * task의 특정 AI agent 작업을 agent_id 기준으로 중단합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface StopAIAgentTaskAgentAssignmentV2PathParams {
  workspace_id: string;
  task_id: string;
  agent_id: string;
}

/**
 * task의 특정 AI agent 작업을 agent_id 기준으로 중단합니다 (v2 workspace-scoped)
 */
export async function stopAIAgentTaskAgentAssignmentV2(config: RiidoClientConfig, params: StopAIAgentTaskAgentAssignmentV2PathParams, options: RiidoRequestOptions = {}): Promise<AIAgentTaskActionResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/tasks/${params.task_id}/agent-assignments/${params.agent_id}/stop`;
  return riidoRequest<AIAgentTaskActionResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * task의 특정 AI agent 작업을 agent_id 기준으로 중단합니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface StopAIAgentTaskAgentAssignmentV2MutationVariables {
  params: StopAIAgentTaskAgentAssignmentV2PathParams;
  options?: RiidoRequestOptions;
}

/**
 * task의 특정 AI agent 작업을 agent_id 기준으로 중단합니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function stopAIAgentTaskAgentAssignmentV2MutationKey(): readonly unknown[] {
  return ["stopAIAgentTaskAgentAssignmentV2"] as const;
}

/**
 * task의 특정 AI agent 작업을 agent_id 기준으로 중단합니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function stopAIAgentTaskAgentAssignmentV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AIAgentTaskActionResponse, StopAIAgentTaskAgentAssignmentV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: stopAIAgentTaskAgentAssignmentV2MutationKey(),
    mutationFn: (variables: StopAIAgentTaskAgentAssignmentV2MutationVariables) => stopAIAgentTaskAgentAssignmentV2(config, variables.params, variables.options ?? {}),
  };
}

/**
 * task participant dropdown에서 할당 가능한 agent 목록을 조회합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface ListAIAgentTaskAssignableAgentsV2PathParams {
  workspace_id: string;
  task_id: string;
}

/**
 * task participant dropdown에서 할당 가능한 agent 목록을 조회합니다 (v2 workspace-scoped)
 */
export async function listAIAgentTaskAssignableAgentsV2(config: RiidoClientConfig, params: ListAIAgentTaskAssignableAgentsV2PathParams, options: RiidoRequestOptions = {}): Promise<AgentClientListResponseV2> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/tasks/${params.task_id}/assignable-agents`;
  return riidoRequest<AgentClientListResponseV2>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * task participant dropdown에서 할당 가능한 agent 목록을 조회합니다 (v2 workspace-scoped)
 * cache tag: `v2.aiAgent.tasks.assignableAgents`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function listAIAgentTaskAssignableAgentsV2QueryKeyRoot(): readonly unknown[] {
  return ["v2.aiAgent.tasks.assignableAgents"] as const;
}

/**
 * task participant dropdown에서 할당 가능한 agent 목록을 조회합니다 (v2 workspace-scoped)
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function listAIAgentTaskAssignableAgentsV2QueryKey(params: ListAIAgentTaskAssignableAgentsV2PathParams): readonly unknown[] {
  return [...listAIAgentTaskAssignableAgentsV2QueryKeyRoot(), params] as const;
}

/**
 * task participant dropdown에서 할당 가능한 agent 목록을 조회합니다 (v2 workspace-scoped)
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function listAIAgentTaskAssignableAgentsV2QueryOptions(config: RiidoClientConfig, params: ListAIAgentTaskAssignableAgentsV2PathParams, options: RiidoQueryOptions<AgentClientListResponseV2> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: listAIAgentTaskAssignableAgentsV2QueryKey(params),
    queryFn: () => listAIAgentTaskAssignableAgentsV2(config, params, { signal }),
  };
}

/**
 * task participant에서 AI agent를 제거하고 작업을 중단합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface UnassignAIAgentTaskV2PathParams {
  workspace_id: string;
  task_id: string;
}

/**
 * task participant에서 AI agent를 제거하고 작업을 중단합니다 (v2 workspace-scoped)
 */
export async function unassignAIAgentTaskV2(config: RiidoClientConfig, params: UnassignAIAgentTaskV2PathParams, body: UnassignAIAgentTaskRequest, options: RiidoRequestOptions = {}): Promise<AIAgentTaskActionResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/tasks/${params.task_id}/assignment`;
  return riidoRequest<AIAgentTaskActionResponse>(config, path, { method: 'DELETE', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * task participant에서 AI agent를 제거하고 작업을 중단합니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface UnassignAIAgentTaskV2MutationVariables {
  params: UnassignAIAgentTaskV2PathParams;
  body: UnassignAIAgentTaskRequest;
  options?: RiidoRequestOptions;
}

/**
 * task participant에서 AI agent를 제거하고 작업을 중단합니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function unassignAIAgentTaskV2MutationKey(): readonly unknown[] {
  return ["unassignAIAgentTaskV2"] as const;
}

/**
 * task participant에서 AI agent를 제거하고 작업을 중단합니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function unassignAIAgentTaskV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AIAgentTaskActionResponse, UnassignAIAgentTaskV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: unassignAIAgentTaskV2MutationKey(),
    mutationFn: (variables: UnassignAIAgentTaskV2MutationVariables) => unassignAIAgentTaskV2(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * task participant dropdown에서 AI agent를 배정합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface AssignAIAgentTaskV2PathParams {
  workspace_id: string;
  task_id: string;
}

/**
 * task participant dropdown에서 AI agent를 배정합니다 (v2 workspace-scoped)
 */
export async function assignAIAgentTaskV2(config: RiidoClientConfig, params: AssignAIAgentTaskV2PathParams, body: AssignAIAgentTaskRequest, options: RiidoRequestOptions = {}): Promise<AIAgentTaskActionResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/tasks/${params.task_id}/assignment`;
  return riidoRequest<AIAgentTaskActionResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * task participant dropdown에서 AI agent를 배정합니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface AssignAIAgentTaskV2MutationVariables {
  params: AssignAIAgentTaskV2PathParams;
  body: AssignAIAgentTaskRequest;
  options?: RiidoRequestOptions;
}

/**
 * task participant dropdown에서 AI agent를 배정합니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function assignAIAgentTaskV2MutationKey(): readonly unknown[] {
  return ["assignAIAgentTaskV2"] as const;
}

/**
 * task participant dropdown에서 AI agent를 배정합니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function assignAIAgentTaskV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AIAgentTaskActionResponse, AssignAIAgentTaskV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: assignAIAgentTaskV2MutationKey(),
    mutationFn: (variables: AssignAIAgentTaskV2MutationVariables) => assignAIAgentTaskV2(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * 호환 task comment route로 AI agent에게 메시지를 전달합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface SubmitAIAgentTaskCommentV2PathParams {
  workspace_id: string;
  task_id: string;
}

/**
 * 호환 task comment route로 AI agent에게 메시지를 전달합니다 (v2 workspace-scoped)
 */
export async function submitAIAgentTaskCommentV2(config: RiidoClientConfig, params: SubmitAIAgentTaskCommentV2PathParams, body: SubmitAIAgentTaskCommentRequest, options: RiidoRequestOptions = {}): Promise<AIAgentTaskActionResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/tasks/${params.task_id}/comments`;
  return riidoRequest<AIAgentTaskActionResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * 호환 task comment route로 AI agent에게 메시지를 전달합니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface SubmitAIAgentTaskCommentV2MutationVariables {
  params: SubmitAIAgentTaskCommentV2PathParams;
  body: SubmitAIAgentTaskCommentRequest;
  options?: RiidoRequestOptions;
}

/**
 * 호환 task comment route로 AI agent에게 메시지를 전달합니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function submitAIAgentTaskCommentV2MutationKey(): readonly unknown[] {
  return ["submitAIAgentTaskCommentV2"] as const;
}

/**
 * 호환 task comment route로 AI agent에게 메시지를 전달합니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function submitAIAgentTaskCommentV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AIAgentTaskActionResponse, SubmitAIAgentTaskCommentV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: submitAIAgentTaskCommentV2MutationKey(),
    mutationFn: (variables: SubmitAIAgentTaskCommentV2MutationVariables) => submitAIAgentTaskCommentV2(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * 온보딩 첫 작업 완료 결과를 task에 기록합니다. 실행 배정을 만들지 않습니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface CompleteAIAgentOnboardingTaskV2PathParams {
  workspace_id: string;
  task_id: string;
}

/**
 * 온보딩 첫 작업 완료 결과를 task에 기록합니다. 실행 배정을 만들지 않습니다 (v2 workspace-scoped)
 */
export async function completeAIAgentOnboardingTaskV2(config: RiidoClientConfig, params: CompleteAIAgentOnboardingTaskV2PathParams, body: CompleteAIAgentOnboardingTaskRequest, options: RiidoRequestOptions = {}): Promise<AIAgentTaskActionResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/tasks/${params.task_id}/onboarding-completion`;
  return riidoRequest<AIAgentTaskActionResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * 온보딩 첫 작업 완료 결과를 task에 기록합니다. 실행 배정을 만들지 않습니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface CompleteAIAgentOnboardingTaskV2MutationVariables {
  params: CompleteAIAgentOnboardingTaskV2PathParams;
  body: CompleteAIAgentOnboardingTaskRequest;
  options?: RiidoRequestOptions;
}

/**
 * 온보딩 첫 작업 완료 결과를 task에 기록합니다. 실행 배정을 만들지 않습니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function completeAIAgentOnboardingTaskV2MutationKey(): readonly unknown[] {
  return ["completeAIAgentOnboardingTaskV2"] as const;
}

/**
 * 온보딩 첫 작업 완료 결과를 task에 기록합니다. 실행 배정을 만들지 않습니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function completeAIAgentOnboardingTaskV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AIAgentTaskActionResponse, CompleteAIAgentOnboardingTaskV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: completeAIAgentOnboardingTaskV2MutationKey(),
    mutationFn: (variables: CompleteAIAgentOnboardingTaskV2MutationVariables) => completeAIAgentOnboardingTaskV2(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * task thread의 stop action으로 AI agent 작업을 중단합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface StopAIAgentTaskV2PathParams {
  workspace_id: string;
  task_id: string;
}

/**
 * task thread의 stop action으로 AI agent 작업을 중단합니다 (v2 workspace-scoped)
 */
export async function stopAIAgentTaskV2(config: RiidoClientConfig, params: StopAIAgentTaskV2PathParams, body: StopAIAgentTaskRequest, options: RiidoRequestOptions = {}): Promise<AIAgentTaskActionResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/tasks/${params.task_id}/stop`;
  return riidoRequest<AIAgentTaskActionResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * task thread의 stop action으로 AI agent 작업을 중단합니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface StopAIAgentTaskV2MutationVariables {
  params: StopAIAgentTaskV2PathParams;
  body: StopAIAgentTaskRequest;
  options?: RiidoRequestOptions;
}

/**
 * task thread의 stop action으로 AI agent 작업을 중단합니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function stopAIAgentTaskV2MutationKey(): readonly unknown[] {
  return ["stopAIAgentTaskV2"] as const;
}

/**
 * task thread의 stop action으로 AI agent 작업을 중단합니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function stopAIAgentTaskV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AIAgentTaskActionResponse, StopAIAgentTaskV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: stopAIAgentTaskV2MutationKey(),
    mutationFn: (variables: StopAIAgentTaskV2MutationVariables) => stopAIAgentTaskV2(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * task의 여러 active AI Agent thread를 하나의 SSE stream으로 구독하기 위한 filter handoff를 조회합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface GetAIAgentTaskThreadStreamSubscriptionV2PathParams {
  workspace_id: string;
  task_id: string;
}

/**
 * task의 여러 active AI Agent thread를 하나의 SSE stream으로 구독하기 위한 filter handoff를 조회합니다 (v2 workspace-scoped)
 */
export async function getAIAgentTaskThreadStreamSubscriptionV2(config: RiidoClientConfig, params: GetAIAgentTaskThreadStreamSubscriptionV2PathParams, options: RiidoRequestOptions = {}): Promise<AIAgentTaskThreadStreamSubscriptionResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/tasks/${params.task_id}/thread-stream-subscription`;
  return riidoRequest<AIAgentTaskThreadStreamSubscriptionResponse>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * task의 여러 active AI Agent thread를 하나의 SSE stream으로 구독하기 위한 filter handoff를 조회합니다 (v2 workspace-scoped)
 * cache tag: `v2.aiAgent.tasks.threadStreamSubscription`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function getAIAgentTaskThreadStreamSubscriptionV2QueryKeyRoot(): readonly unknown[] {
  return ["v2.aiAgent.tasks.threadStreamSubscription"] as const;
}

/**
 * task의 여러 active AI Agent thread를 하나의 SSE stream으로 구독하기 위한 filter handoff를 조회합니다 (v2 workspace-scoped)
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function getAIAgentTaskThreadStreamSubscriptionV2QueryKey(params: GetAIAgentTaskThreadStreamSubscriptionV2PathParams): readonly unknown[] {
  return [...getAIAgentTaskThreadStreamSubscriptionV2QueryKeyRoot(), params] as const;
}

/**
 * task의 여러 active AI Agent thread를 하나의 SSE stream으로 구독하기 위한 filter handoff를 조회합니다 (v2 workspace-scoped)
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function getAIAgentTaskThreadStreamSubscriptionV2QueryOptions(config: RiidoClientConfig, params: GetAIAgentTaskThreadStreamSubscriptionV2PathParams, options: RiidoQueryOptions<AIAgentTaskThreadStreamSubscriptionResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: getAIAgentTaskThreadStreamSubscriptionV2QueryKey(params),
    queryFn: () => getAIAgentTaskThreadStreamSubscriptionV2(config, params, { signal }),
  };
}

/**
 * active stream link가 있을 때만 이어서 연결할 수 있도록 AI Agent task thread 목록을 조회합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface ListAIAgentTaskThreadsV2PathParams {
  workspace_id: string;
  task_id: string;
}

/**
 * active stream link가 있을 때만 이어서 연결할 수 있도록 AI Agent task thread 목록을 조회합니다 (v2 workspace-scoped)
 */
export async function listAIAgentTaskThreadsV2(config: RiidoClientConfig, params: ListAIAgentTaskThreadsV2PathParams, options: RiidoRequestOptions = {}): Promise<AIAgentTaskThreadCollectionResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/tasks/${params.task_id}/threads`;
  return riidoRequest<AIAgentTaskThreadCollectionResponse>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * active stream link가 있을 때만 이어서 연결할 수 있도록 AI Agent task thread 목록을 조회합니다 (v2 workspace-scoped)
 * cache tag: `v2.aiAgent.tasks.threads`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function listAIAgentTaskThreadsV2QueryKeyRoot(): readonly unknown[] {
  return ["v2.aiAgent.tasks.threads"] as const;
}

/**
 * active stream link가 있을 때만 이어서 연결할 수 있도록 AI Agent task thread 목록을 조회합니다 (v2 workspace-scoped)
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function listAIAgentTaskThreadsV2QueryKey(params: ListAIAgentTaskThreadsV2PathParams): readonly unknown[] {
  return [...listAIAgentTaskThreadsV2QueryKeyRoot(), params] as const;
}

/**
 * active stream link가 있을 때만 이어서 연결할 수 있도록 AI Agent task thread 목록을 조회합니다 (v2 workspace-scoped)
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function listAIAgentTaskThreadsV2QueryOptions(config: RiidoClientConfig, params: ListAIAgentTaskThreadsV2PathParams, options: RiidoQueryOptions<AIAgentTaskThreadCollectionResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: listAIAgentTaskThreadsV2QueryKey(params),
    queryFn: () => listAIAgentTaskThreadsV2(config, params, { signal }),
  };
}

/**
 * task thread message로 AI agent에게 다음 작업 지시를 전달합니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface CreateAIAgentTaskThreadMessageV2PathParams {
  workspace_id: string;
  task_id: string;
  thread_id: string;
}

/**
 * task thread message로 AI agent에게 다음 작업 지시를 전달합니다 (v2 workspace-scoped)
 */
export async function createAIAgentTaskThreadMessageV2(config: RiidoClientConfig, params: CreateAIAgentTaskThreadMessageV2PathParams, body: CreateAIAgentTaskThreadMessageRequest, options: RiidoRequestOptions = {}): Promise<AIAgentTaskActionResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/tasks/${params.task_id}/threads/${params.thread_id}/messages`;
  return riidoRequest<AIAgentTaskActionResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * task thread message로 AI agent에게 다음 작업 지시를 전달합니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface CreateAIAgentTaskThreadMessageV2MutationVariables {
  params: CreateAIAgentTaskThreadMessageV2PathParams;
  body: CreateAIAgentTaskThreadMessageRequest;
  options?: RiidoRequestOptions;
}

/**
 * task thread message로 AI agent에게 다음 작업 지시를 전달합니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function createAIAgentTaskThreadMessageV2MutationKey(): readonly unknown[] {
  return ["createAIAgentTaskThreadMessageV2"] as const;
}

/**
 * task thread message로 AI agent에게 다음 작업 지시를 전달합니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function createAIAgentTaskThreadMessageV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AIAgentTaskActionResponse, CreateAIAgentTaskThreadMessageV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: createAIAgentTaskThreadMessageV2MutationKey(),
    mutationFn: (variables: CreateAIAgentTaskThreadMessageV2MutationVariables) => createAIAgentTaskThreadMessageV2(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * task thread message에 사람 멤버의 emoji reaction을 남깁니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface AddAIAgentTaskThreadMessageReactionV2PathParams {
  workspace_id: string;
  task_id: string;
  thread_id: string;
  message_id: string;
}

/**
 * task thread message에 사람 멤버의 emoji reaction을 남깁니다 (v2 workspace-scoped)
 */
export async function addAIAgentTaskThreadMessageReactionV2(config: RiidoClientConfig, params: AddAIAgentTaskThreadMessageReactionV2PathParams, body: AddAIAgentTaskThreadMessageReactionRequest, options: RiidoRequestOptions = {}): Promise<AIAgentTaskThreadMessageReactionsResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/tasks/${params.task_id}/threads/${params.thread_id}/messages/${params.message_id}/reactions`;
  return riidoRequest<AIAgentTaskThreadMessageReactionsResponse>(config, path, { method: 'POST', signal: options.signal, headers: riidoViewerHeaders(options), body: JSON.stringify(body) });
}

/**
 * task thread message에 사람 멤버의 emoji reaction을 남깁니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface AddAIAgentTaskThreadMessageReactionV2MutationVariables {
  params: AddAIAgentTaskThreadMessageReactionV2PathParams;
  body: AddAIAgentTaskThreadMessageReactionRequest;
  options?: RiidoRequestOptions;
}

/**
 * task thread message에 사람 멤버의 emoji reaction을 남깁니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function addAIAgentTaskThreadMessageReactionV2MutationKey(): readonly unknown[] {
  return ["addAIAgentTaskThreadMessageReactionV2"] as const;
}

/**
 * task thread message에 사람 멤버의 emoji reaction을 남깁니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function addAIAgentTaskThreadMessageReactionV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AIAgentTaskThreadMessageReactionsResponse, AddAIAgentTaskThreadMessageReactionV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: addAIAgentTaskThreadMessageReactionV2MutationKey(),
    mutationFn: (variables: AddAIAgentTaskThreadMessageReactionV2MutationVariables) => addAIAgentTaskThreadMessageReactionV2(config, variables.params, variables.body, variables.options ?? {}),
  };
}

/**
 * task thread message에서 사람 멤버 자신의 emoji reaction을 지웁니다 (v2 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface DeleteAIAgentTaskThreadMessageReactionV2PathParams {
  workspace_id: string;
  task_id: string;
  thread_id: string;
  message_id: string;
  emoji: string;
}

/**
 * task thread message에서 사람 멤버 자신의 emoji reaction을 지웁니다 (v2 workspace-scoped)
 */
export async function deleteAIAgentTaskThreadMessageReactionV2(config: RiidoClientConfig, params: DeleteAIAgentTaskThreadMessageReactionV2PathParams, options: RiidoRequestOptions = {}): Promise<AIAgentTaskThreadMessageReactionsResponse> {
  const path = `/v2/client/workspaces/${params.workspace_id}/ai-agent/tasks/${params.task_id}/threads/${params.thread_id}/messages/${params.message_id}/reactions/${params.emoji}`;
  return riidoRequest<AIAgentTaskThreadMessageReactionsResponse>(config, path, { method: 'DELETE', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * task thread message에서 사람 멤버 자신의 emoji reaction을 지웁니다 (v2 workspace-scoped)
 * mutation 함수에 전달하는 변수입니다.
 */
export interface DeleteAIAgentTaskThreadMessageReactionV2MutationVariables {
  params: DeleteAIAgentTaskThreadMessageReactionV2PathParams;
  options?: RiidoRequestOptions;
}

/**
 * task thread message에서 사람 멤버 자신의 emoji reaction을 지웁니다 (v2 workspace-scoped)
 * 이 mutation을 구분하는 React Query mutation key입니다.
 */
export function deleteAIAgentTaskThreadMessageReactionV2MutationKey(): readonly unknown[] {
  return ["deleteAIAgentTaskThreadMessageReactionV2"] as const;
}

/**
 * task thread message에서 사람 멤버 자신의 emoji reaction을 지웁니다 (v2 workspace-scoped)
 * useMutation에 전달할 수 있는 옵션입니다.
 */
export function deleteAIAgentTaskThreadMessageReactionV2MutationOptions(config: RiidoClientConfig, options: RiidoMutationOptions<AIAgentTaskThreadMessageReactionsResponse, DeleteAIAgentTaskThreadMessageReactionV2MutationVariables> = {}) {
  return {
    ...options,
    mutationKey: deleteAIAgentTaskThreadMessageReactionV2MutationKey(),
    mutationFn: (variables: DeleteAIAgentTaskThreadMessageReactionV2MutationVariables) => deleteAIAgentTaskThreadMessageReactionV2(config, variables.params, variables.options ?? {}),
  };
}

/**
 * AI Agent task thread를 user/agent/progress message history로 조회합니다 (v3 workspace-scoped)
 * 경로 파라미터입니다.
 */
export interface ListAIAgentTaskThreadHistoryV3PathParams {
  workspace_id: string;
  task_id: string;
}

/**
 * AI Agent task thread를 user/agent/progress message history로 조회합니다 (v3 workspace-scoped)
 */
export async function listAIAgentTaskThreadHistoryV3(config: RiidoClientConfig, params: ListAIAgentTaskThreadHistoryV3PathParams, options: RiidoRequestOptions = {}): Promise<AIAgentTaskThreadHistoryCollectionResponse> {
  const path = `/v3/client/workspaces/${params.workspace_id}/ai-agent/tasks/${params.task_id}/threads`;
  return riidoRequest<AIAgentTaskThreadHistoryCollectionResponse>(config, path, { method: 'GET', signal: options.signal, headers: riidoViewerHeaders(options) });
}

/**
 * AI Agent task thread를 user/agent/progress message history로 조회합니다 (v3 workspace-scoped)
 * cache tag: `v3.aiAgent.tasks.threads`
 * 이 endpoint cache 전체를 무효화할 때 사용하는 root query key입니다.
 */
export function listAIAgentTaskThreadHistoryV3QueryKeyRoot(): readonly unknown[] {
  return ["v3.aiAgent.tasks.threads"] as const;
}

/**
 * AI Agent task thread를 user/agent/progress message history로 조회합니다 (v3 workspace-scoped)
 * 이 호출에 사용하는 React Query 키입니다.
 */
export function listAIAgentTaskThreadHistoryV3QueryKey(params: ListAIAgentTaskThreadHistoryV3PathParams): readonly unknown[] {
  return [...listAIAgentTaskThreadHistoryV3QueryKeyRoot(), params] as const;
}

/**
 * AI Agent task thread를 user/agent/progress message history로 조회합니다 (v3 workspace-scoped)
 * useQuery 또는 queryClient.prefetchQuery에 전달할 수 있는 옵션입니다.
 */
export function listAIAgentTaskThreadHistoryV3QueryOptions(config: RiidoClientConfig, params: ListAIAgentTaskThreadHistoryV3PathParams, options: RiidoQueryOptions<AIAgentTaskThreadHistoryCollectionResponse> = {}) {
  const { signal, ...queryOptions } = options;
  return {
    ...queryOptions,
    queryKey: listAIAgentTaskThreadHistoryV3QueryKey(params),
    queryFn: () => listAIAgentTaskThreadHistoryV3(config, params, { signal }),
  };
}

/**
 * Figma agent 추가 화면에서 AI agent 설정을 생성합니다
 * 계약 generated path: `aiAgent.agents.create`
 * 검색용 generated 경로: `agents.create`
 * 접근 예시: `riido.aiAgent.agents.create`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface CreateAIAgentEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (body: CreateAgentConfigurationRequest, options?: RiidoRequestOptions) => Promise<AgentClientRecordResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AgentClientRecordResponse, CreateAIAgentMutationVariables>) => ReturnType<typeof createAIAgentMutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AgentClientRecordResponse, CreateAIAgentMutationVariables>) => ReturnType<typeof createAIAgentMutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly bootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.devices.runtimes` cache tag를 무효화합니다.
     */
    readonly devicesRuntimes: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly tasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * agent를 삭제하고 queued/running assignment를 강제로 정리합니다
 * 계약 generated path: `aiAgent.agents.delete`
 * 검색용 generated 경로: `agents.delete`
 * 접근 예시: `riido.aiAgent.agents.delete`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface DeleteAIAgentEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: DeleteAIAgentPathParams, options?: RiidoRequestOptions) => Promise<DeleteAgentResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<DeleteAgentResponse, DeleteAIAgentMutationVariables>) => ReturnType<typeof deleteAIAgentMutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<DeleteAgentResponse, DeleteAIAgentMutationVariables>) => ReturnType<typeof deleteAIAgentMutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly bootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.devices.runtimes` cache tag를 무효화합니다.
     */
    readonly devicesRuntimes: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.agents.editability` cache tag를 무효화합니다.
     */
    readonly agentsEditability: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly tasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.tasks.threads` cache tag를 무효화합니다.
     */
    readonly tasksThreads: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * 할당된 task가 없을 때 agent 표시/설정 필드를 수정합니다
 * 계약 generated path: `aiAgent.agents.updateConfiguration`
 * 검색용 generated 경로: `agents.updateConfiguration`
 * 접근 예시: `riido.aiAgent.agents.updateConfiguration`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface UpdateAIAgentConfigurationEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: UpdateAIAgentConfigurationPathParams, body: UpdateAgentConfigurationRequest, options?: RiidoRequestOptions) => Promise<AgentClientRecordResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AgentClientRecordResponse, UpdateAIAgentConfigurationMutationVariables>) => ReturnType<typeof updateAIAgentConfigurationMutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AgentClientRecordResponse, UpdateAIAgentConfigurationMutationVariables>) => ReturnType<typeof updateAIAgentConfigurationMutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly bootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.agents.editability` cache tag를 무효화합니다.
     */
    readonly agentsEditability: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly tasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 상세를 조회합니다
 * 계약 generated path: `aiAgent.agents.daemon.details`
 * 검색용 generated 경로: `agents.daemon.details`
 * 접근 예시: `riido.aiAgent.agents.daemon.details`
 * cache tag: `aiAgent.agents.daemon`
 */
export interface GetAIAgentDaemonEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: GetAIAgentDaemonPathParams, options?: RiidoRequestOptions) => Promise<DeviceDaemonDetailResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: GetAIAgentDaemonPathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: GetAIAgentDaemonPathParams, options?: RiidoQueryOptions<DeviceDaemonDetailResponse>) => ReturnType<typeof getAIAgentDaemonQueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: GetAIAgentDaemonPathParams, options?: RiidoQueryOptions<DeviceDaemonDetailResponse>) => ReturnType<typeof getAIAgentDaemonQueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: GetAIAgentDaemonPathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: GetAIAgentDaemonPathParams, options?: RiidoQueryOptions<DeviceDaemonDetailResponse>) => Promise<void>;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 재시작을 요청합니다
 * 계약 generated path: `aiAgent.agents.daemon.restart`
 * 검색용 generated 경로: `agents.daemon.restart`
 * 접근 예시: `riido.aiAgent.agents.daemon.restart`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface RestartAIAgentDaemonEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: RestartAIAgentDaemonPathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => Promise<DeviceDaemonCommandResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, RestartAIAgentDaemonMutationVariables>) => ReturnType<typeof restartAIAgentDaemonMutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, RestartAIAgentDaemonMutationVariables>) => ReturnType<typeof restartAIAgentDaemonMutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `aiAgent.agents.daemon` cache tag를 무효화합니다.
     */
    readonly agentsDaemon: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.devices.runtimes` cache tag를 무효화합니다.
     */
    readonly devicesRuntimes: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 시작을 요청합니다
 * 계약 generated path: `aiAgent.agents.daemon.start`
 * 검색용 generated 경로: `agents.daemon.start`
 * 접근 예시: `riido.aiAgent.agents.daemon.start`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface StartAIAgentDaemonEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: StartAIAgentDaemonPathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => Promise<DeviceDaemonCommandResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, StartAIAgentDaemonMutationVariables>) => ReturnType<typeof startAIAgentDaemonMutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, StartAIAgentDaemonMutationVariables>) => ReturnType<typeof startAIAgentDaemonMutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `aiAgent.agents.daemon` cache tag를 무효화합니다.
     */
    readonly agentsDaemon: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.devices.runtimes` cache tag를 무효화합니다.
     */
    readonly devicesRuntimes: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 중지를 요청합니다
 * 계약 generated path: `aiAgent.agents.daemon.stop`
 * 검색용 generated 경로: `agents.daemon.stop`
 * 접근 예시: `riido.aiAgent.agents.daemon.stop`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface StopAIAgentDaemonEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: StopAIAgentDaemonPathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => Promise<DeviceDaemonCommandResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, StopAIAgentDaemonMutationVariables>) => ReturnType<typeof stopAIAgentDaemonMutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, StopAIAgentDaemonMutationVariables>) => ReturnType<typeof stopAIAgentDaemonMutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `aiAgent.agents.daemon` cache tag를 무효화합니다.
     */
    readonly agentsDaemon: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.devices.runtimes` cache tag를 무효화합니다.
     */
    readonly devicesRuntimes: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * 에이전트 현재 작업·큐·실행 기록·활동을 조회합니다.
 * 계약 generated path: `aiAgent.agents.dashboard`
 * 검색용 generated 경로: `agents.dashboard`
 * 접근 예시: `riido.aiAgent.agents.dashboard`
 * cache tag: `aiAgent.agents.dashboard`
 */
export interface GetAgentDashboardEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: GetAgentDashboardPathParams, options?: RiidoRequestOptions) => Promise<AgentDashboardResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: GetAgentDashboardPathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: GetAgentDashboardPathParams, options?: RiidoQueryOptions<AgentDashboardResponse>) => ReturnType<typeof getAgentDashboardQueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: GetAgentDashboardPathParams, options?: RiidoQueryOptions<AgentDashboardResponse>) => ReturnType<typeof getAgentDashboardQueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: GetAgentDashboardPathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: GetAgentDashboardPathParams, options?: RiidoQueryOptions<AgentDashboardResponse>) => Promise<void>;
}

/**
 * client control 활성화 전에 agent 수정 가능 여부를 조회합니다
 * 계약 generated path: `aiAgent.agents.editability`
 * 검색용 generated 경로: `agents.editability`
 * 접근 예시: `riido.aiAgent.agents.editability`
 * cache tag: `aiAgent.agents.editability`
 */
export interface GetAIAgentEditabilityEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: GetAIAgentEditabilityPathParams, options?: RiidoRequestOptions) => Promise<AgentEditabilityResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: GetAIAgentEditabilityPathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: GetAIAgentEditabilityPathParams, options?: RiidoQueryOptions<AgentEditabilityResponse>) => ReturnType<typeof getAIAgentEditabilityQueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: GetAIAgentEditabilityPathParams, options?: RiidoQueryOptions<AgentEditabilityResponse>) => ReturnType<typeof getAIAgentEditabilityQueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: GetAIAgentEditabilityPathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: GetAIAgentEditabilityPathParams, options?: RiidoQueryOptions<AgentEditabilityResponse>) => Promise<void>;
}

/**
 * web 또는 desktop webview client의 AI Agent 설정/온보딩 초기 데이터와 bootstrap.agents[] agent list를 조회합니다
 * 계약 generated path: `aiAgent.bootstrap`
 * 검색용 generated 경로: `bootstrap`
 * 접근 예시: `riido.aiAgent.bootstrap`
 * cache tag: `aiAgent.bootstrap`
 */
export interface GetAIAgentClientBootstrapEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (options?: RiidoRequestOptions) => Promise<ClientBootstrapResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: () => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (options?: RiidoQueryOptions<ClientBootstrapResponse>) => ReturnType<typeof getAIAgentClientBootstrapQueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (options?: RiidoQueryOptions<ClientBootstrapResponse>) => ReturnType<typeof getAIAgentClientBootstrapQueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, options?: RiidoQueryOptions<ClientBootstrapResponse>) => Promise<void>;
}

/**
 * 권한이 확인된 principal의 device runtime 상태를 조회합니다
 * 계약 generated path: `aiAgent.devices.runtimes`
 * 검색용 generated 경로: `devices.runtimes`
 * 접근 예시: `riido.aiAgent.devices.runtimes`
 * cache tag: `aiAgent.devices.runtimes`
 */
export interface ListAIAgentDeviceRuntimesEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (options?: RiidoRequestOptions) => Promise<DeviceRuntimeListResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: () => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (options?: RiidoQueryOptions<DeviceRuntimeListResponse>) => ReturnType<typeof listAIAgentDeviceRuntimesQueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (options?: RiidoQueryOptions<DeviceRuntimeListResponse>) => ReturnType<typeof listAIAgentDeviceRuntimesQueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, options?: RiidoQueryOptions<DeviceRuntimeListResponse>) => Promise<void>;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 상세를 조회합니다
 * 계약 generated path: `aiAgent.devices.daemon.details`
 * 검색용 generated 경로: `devices.daemon.details`
 * 접근 예시: `riido.aiAgent.devices.daemon.details`
 * cache tag: `aiAgent.devices.daemon`
 */
export interface GetAIAgentDeviceDaemonEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: GetAIAgentDeviceDaemonPathParams, options?: RiidoRequestOptions) => Promise<DeviceDaemonDetailResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: GetAIAgentDeviceDaemonPathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: GetAIAgentDeviceDaemonPathParams, options?: RiidoQueryOptions<DeviceDaemonDetailResponse>) => ReturnType<typeof getAIAgentDeviceDaemonQueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: GetAIAgentDeviceDaemonPathParams, options?: RiidoQueryOptions<DeviceDaemonDetailResponse>) => ReturnType<typeof getAIAgentDeviceDaemonQueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: GetAIAgentDeviceDaemonPathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: GetAIAgentDeviceDaemonPathParams, options?: RiidoQueryOptions<DeviceDaemonDetailResponse>) => Promise<void>;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 재시작을 요청합니다
 * 계약 generated path: `aiAgent.devices.daemon.restart`
 * 검색용 generated 경로: `devices.daemon.restart`
 * 접근 예시: `riido.aiAgent.devices.daemon.restart`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface RestartAIAgentDeviceDaemonEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: RestartAIAgentDeviceDaemonPathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => Promise<DeviceDaemonCommandResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, RestartAIAgentDeviceDaemonMutationVariables>) => ReturnType<typeof restartAIAgentDeviceDaemonMutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, RestartAIAgentDeviceDaemonMutationVariables>) => ReturnType<typeof restartAIAgentDeviceDaemonMutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `aiAgent.devices.daemon` cache tag를 무효화합니다.
     */
    readonly devicesDaemon: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.devices.runtimes` cache tag를 무효화합니다.
     */
    readonly devicesRuntimes: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 시작을 요청합니다
 * 계약 generated path: `aiAgent.devices.daemon.start`
 * 검색용 generated 경로: `devices.daemon.start`
 * 접근 예시: `riido.aiAgent.devices.daemon.start`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface StartAIAgentDeviceDaemonEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: StartAIAgentDeviceDaemonPathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => Promise<DeviceDaemonCommandResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, StartAIAgentDeviceDaemonMutationVariables>) => ReturnType<typeof startAIAgentDeviceDaemonMutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, StartAIAgentDeviceDaemonMutationVariables>) => ReturnType<typeof startAIAgentDeviceDaemonMutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `aiAgent.devices.daemon` cache tag를 무효화합니다.
     */
    readonly devicesDaemon: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.devices.runtimes` cache tag를 무효화합니다.
     */
    readonly devicesRuntimes: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 중지를 요청합니다
 * 계약 generated path: `aiAgent.devices.daemon.stop`
 * 검색용 generated 경로: `devices.daemon.stop`
 * 접근 예시: `riido.aiAgent.devices.daemon.stop`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface StopAIAgentDeviceDaemonEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: StopAIAgentDeviceDaemonPathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => Promise<DeviceDaemonCommandResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, StopAIAgentDeviceDaemonMutationVariables>) => ReturnType<typeof stopAIAgentDeviceDaemonMutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, StopAIAgentDeviceDaemonMutationVariables>) => ReturnType<typeof stopAIAgentDeviceDaemonMutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `aiAgent.devices.daemon` cache tag를 무효화합니다.
     */
    readonly devicesDaemon: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.devices.runtimes` cache tag를 무효화합니다.
     */
    readonly devicesRuntimes: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 목록을 조회합니다
 * 계약 generated path: `aiAgent.devices.daemons.list`
 * 검색용 generated 경로: `devices.daemons.list`
 * 접근 예시: `riido.aiAgent.devices.daemons.list`
 * cache tag: `aiAgent.devices.daemons`
 */
export interface ListAIAgentDeviceDaemonsEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: ListAIAgentDeviceDaemonsPathParams, options?: RiidoRequestOptions) => Promise<DeviceDaemonListResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: ListAIAgentDeviceDaemonsPathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: ListAIAgentDeviceDaemonsPathParams, options?: RiidoQueryOptions<DeviceDaemonListResponse>) => ReturnType<typeof listAIAgentDeviceDaemonsQueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: ListAIAgentDeviceDaemonsPathParams, options?: RiidoQueryOptions<DeviceDaemonListResponse>) => ReturnType<typeof listAIAgentDeviceDaemonsQueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: ListAIAgentDeviceDaemonsPathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: ListAIAgentDeviceDaemonsPathParams, options?: RiidoQueryOptions<DeviceDaemonListResponse>) => Promise<void>;
}

/**
 * editability, work status, runtime snapshot, task-thread progress에 대한 AI Agent client update를 스트리밍합니다
 * 계약 generated path: `aiAgent.events.stream`
 * 검색용 generated 경로: `events.stream`
 * 접근 예시: `riido.aiAgent.events.stream`
 * cache tag: `aiAgent.events.stream`
 */
export interface StreamAIAgentClientEventsEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (options?: RiidoRequestOptions) => Promise<Response>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: () => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (options?: RiidoQueryOptions<Response>) => ReturnType<typeof streamAIAgentClientEventsQueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (options?: RiidoQueryOptions<Response>) => ReturnType<typeof streamAIAgentClientEventsQueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, options?: RiidoQueryOptions<Response>) => Promise<void>;
}

/**
 * AI Agent 온보딩에서 사용할 서버 제공 fixture 목록을 조회합니다
 * 계약 generated path: `aiAgent.onboarding.fixtures`
 * 검색용 generated 경로: `onboarding.fixtures`
 * 접근 예시: `riido.aiAgent.onboarding.fixtures`
 * cache tag: `aiAgent.onboarding.fixtures`
 */
export interface ListAIAgentOnboardingFixturesEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (options?: RiidoRequestOptions) => Promise<AgentOnboardingFixtureListResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: () => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (options?: RiidoQueryOptions<AgentOnboardingFixtureListResponse>) => ReturnType<typeof listAIAgentOnboardingFixturesQueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (options?: RiidoQueryOptions<AgentOnboardingFixtureListResponse>) => ReturnType<typeof listAIAgentOnboardingFixturesQueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, options?: RiidoQueryOptions<AgentOnboardingFixtureListResponse>) => Promise<void>;
}

/**
 * 선택한 onboarding fixture를 기준으로 일반 AI agent를 생성합니다
 * 계약 generated path: `aiAgent.onboarding.fixtures.createAgent`
 * 검색용 generated 경로: `onboarding.fixtures.createAgent`
 * 접근 예시: `riido.aiAgent.onboarding.fixtures.createAgent`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface CreateAIAgentFromOnboardingFixtureEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: CreateAIAgentFromOnboardingFixturePathParams, body: CreateOnboardingAgentRequest, options?: RiidoRequestOptions) => Promise<AgentClientRecordResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AgentClientRecordResponse, CreateAIAgentFromOnboardingFixtureMutationVariables>) => ReturnType<typeof createAIAgentFromOnboardingFixtureMutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AgentClientRecordResponse, CreateAIAgentFromOnboardingFixtureMutationVariables>) => ReturnType<typeof createAIAgentFromOnboardingFixtureMutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly bootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.devices.runtimes` cache tag를 무효화합니다.
     */
    readonly devicesRuntimes: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly tasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * AI agent 프로필 썸네일 업로드 intent를 발급합니다
 * 계약 generated path: `aiAgent.profileThumbnails.uploads.create`
 * 검색용 generated 경로: `profileThumbnails.uploads.create`
 * 접근 예시: `riido.aiAgent.profileThumbnails.uploads.create`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface CreateAIAgentProfileThumbnailUploadEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (body: CreateAgentProfileThumbnailUploadRequest, options?: RiidoRequestOptions) => Promise<AgentProfileThumbnailUploadResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AgentProfileThumbnailUploadResponse, CreateAIAgentProfileThumbnailUploadMutationVariables>) => ReturnType<typeof createAIAgentProfileThumbnailUploadMutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AgentProfileThumbnailUploadResponse, CreateAIAgentProfileThumbnailUploadMutationVariables>) => ReturnType<typeof createAIAgentProfileThumbnailUploadMutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
  };
}

/**
 * 실행에서 읽은 자료 기록을 현재 viewer 권한으로 조회합니다.
 * 계약 generated path: `aiAgent.runs.reads`
 * 검색용 generated 경로: `runs.reads`
 * 접근 예시: `riido.aiAgent.runs.reads`
 * cache tag: `v1.runs.reads`
 */
export interface ListAIAgentRunReadsEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: ListAIAgentRunReadsPathParams, options?: RiidoRequestOptions) => Promise<AIAgentRunReadsResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: ListAIAgentRunReadsPathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: ListAIAgentRunReadsPathParams, options?: RiidoQueryOptions<AIAgentRunReadsResponse>) => ReturnType<typeof listAIAgentRunReadsQueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: ListAIAgentRunReadsPathParams, options?: RiidoQueryOptions<AIAgentRunReadsResponse>) => ReturnType<typeof listAIAgentRunReadsQueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: ListAIAgentRunReadsPathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: ListAIAgentRunReadsPathParams, options?: RiidoQueryOptions<AIAgentRunReadsResponse>) => Promise<void>;
}

/**
 * task participant dropdown에서 할당 가능한 agent 목록을 조회합니다
 * 계약 generated path: `aiAgent.tasks.assignableAgents`
 * 검색용 generated 경로: `tasks.assignableAgents`
 * 접근 예시: `riido.aiAgent.tasks.assignableAgents`
 * cache tag: `aiAgent.tasks.assignableAgents`
 */
export interface ListAIAgentTaskAssignableAgentsEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: ListAIAgentTaskAssignableAgentsPathParams, options?: RiidoRequestOptions) => Promise<AgentClientListResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: ListAIAgentTaskAssignableAgentsPathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: ListAIAgentTaskAssignableAgentsPathParams, options?: RiidoQueryOptions<AgentClientListResponse>) => ReturnType<typeof listAIAgentTaskAssignableAgentsQueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: ListAIAgentTaskAssignableAgentsPathParams, options?: RiidoQueryOptions<AgentClientListResponse>) => ReturnType<typeof listAIAgentTaskAssignableAgentsQueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: ListAIAgentTaskAssignableAgentsPathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: ListAIAgentTaskAssignableAgentsPathParams, options?: RiidoQueryOptions<AgentClientListResponse>) => Promise<void>;
}

/**
 * task participant에서 AI agent를 제거하고 작업을 중단합니다
 * 계약 generated path: `aiAgent.tasks.unassign`
 * 검색용 generated 경로: `tasks.unassign`
 * 접근 예시: `riido.aiAgent.tasks.unassign`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface UnassignAIAgentTaskEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: UnassignAIAgentTaskPathParams, body: UnassignAIAgentTaskRequest, options?: RiidoRequestOptions) => Promise<AIAgentTaskActionResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, UnassignAIAgentTaskMutationVariables>) => ReturnType<typeof unassignAIAgentTaskMutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, UnassignAIAgentTaskMutationVariables>) => ReturnType<typeof unassignAIAgentTaskMutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly bootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly tasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.tasks.threads` cache tag를 무효화합니다.
     */
    readonly tasksThreads: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * task participant dropdown에서 AI agent를 배정합니다
 * 계약 generated path: `aiAgent.tasks.assign`
 * 검색용 generated 경로: `tasks.assign`
 * 접근 예시: `riido.aiAgent.tasks.assign`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface AssignAIAgentTaskEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: AssignAIAgentTaskPathParams, body: AssignAIAgentTaskRequest, options?: RiidoRequestOptions) => Promise<AIAgentTaskActionResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, AssignAIAgentTaskMutationVariables>) => ReturnType<typeof assignAIAgentTaskMutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, AssignAIAgentTaskMutationVariables>) => ReturnType<typeof assignAIAgentTaskMutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly bootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly tasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.tasks.threads` cache tag를 무효화합니다.
     */
    readonly tasksThreads: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * 호환 task comment route로 AI agent에게 메시지를 전달합니다
 * 계약 generated path: `aiAgent.tasks.submitComment`
 * 검색용 generated 경로: `tasks.submitComment`
 * 접근 예시: `riido.aiAgent.tasks.submitComment`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface SubmitAIAgentTaskCommentEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: SubmitAIAgentTaskCommentPathParams, body: SubmitAIAgentTaskCommentRequest, options?: RiidoRequestOptions) => Promise<AIAgentTaskActionResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, SubmitAIAgentTaskCommentMutationVariables>) => ReturnType<typeof submitAIAgentTaskCommentMutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, SubmitAIAgentTaskCommentMutationVariables>) => ReturnType<typeof submitAIAgentTaskCommentMutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly bootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly tasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.tasks.threads` cache tag를 무효화합니다.
     */
    readonly tasksThreads: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * task thread의 stop action으로 AI agent 작업을 중단합니다
 * 계약 generated path: `aiAgent.tasks.stop`
 * 검색용 generated 경로: `tasks.stop`
 * 접근 예시: `riido.aiAgent.tasks.stop`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface StopAIAgentTaskEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: StopAIAgentTaskPathParams, body: StopAIAgentTaskRequest, options?: RiidoRequestOptions) => Promise<AIAgentTaskActionResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, StopAIAgentTaskMutationVariables>) => ReturnType<typeof stopAIAgentTaskMutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, StopAIAgentTaskMutationVariables>) => ReturnType<typeof stopAIAgentTaskMutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly bootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly tasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.tasks.threads` cache tag를 무효화합니다.
     */
    readonly tasksThreads: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * active stream link가 있을 때만 이어서 연결할 수 있도록 AI Agent task thread 목록을 조회합니다
 * 계약 generated path: `aiAgent.tasks.threads`
 * 검색용 generated 경로: `tasks.threads`
 * 접근 예시: `riido.aiAgent.tasks.threads`
 * cache tag: `aiAgent.tasks.threads`
 */
export interface ListAIAgentTaskThreadsEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: ListAIAgentTaskThreadsPathParams, options?: RiidoRequestOptions) => Promise<AIAgentTaskThreadCollectionResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: ListAIAgentTaskThreadsPathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: ListAIAgentTaskThreadsPathParams, options?: RiidoQueryOptions<AIAgentTaskThreadCollectionResponse>) => ReturnType<typeof listAIAgentTaskThreadsQueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: ListAIAgentTaskThreadsPathParams, options?: RiidoQueryOptions<AIAgentTaskThreadCollectionResponse>) => ReturnType<typeof listAIAgentTaskThreadsQueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: ListAIAgentTaskThreadsPathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: ListAIAgentTaskThreadsPathParams, options?: RiidoQueryOptions<AIAgentTaskThreadCollectionResponse>) => Promise<void>;
}

/**
 * task thread message로 AI agent에게 다음 작업 지시를 전달합니다
 * 계약 generated path: `aiAgent.tasks.threadMessages.create`
 * 검색용 generated 경로: `tasks.threadMessages.create`
 * 접근 예시: `riido.aiAgent.tasks.threadMessages.create`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface CreateAIAgentTaskThreadMessageEndpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: CreateAIAgentTaskThreadMessagePathParams, body: CreateAIAgentTaskThreadMessageRequest, options?: RiidoRequestOptions) => Promise<AIAgentTaskActionResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, CreateAIAgentTaskThreadMessageMutationVariables>) => ReturnType<typeof createAIAgentTaskThreadMessageMutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, CreateAIAgentTaskThreadMessageMutationVariables>) => ReturnType<typeof createAIAgentTaskThreadMessageMutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly bootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly tasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * `aiAgent.tasks.threads` cache tag를 무효화합니다.
     */
    readonly tasksThreads: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * Figma agent 추가 화면에서 AI agent 설정을 생성합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.agents.create`
 * 검색용 generated 경로: `aiAgent.agents.create`
 * 접근 예시: `riido.v2.aiAgent.agents.create`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface CreateAIAgentV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: CreateAIAgentV2PathParams, body: CreateAgentConfigurationRequest, options?: RiidoRequestOptions) => Promise<AgentClientRecordResponseV2>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AgentClientRecordResponseV2, CreateAIAgentV2MutationVariables>) => ReturnType<typeof createAIAgentV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AgentClientRecordResponseV2, CreateAIAgentV2MutationVariables>) => ReturnType<typeof createAIAgentV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `v2.aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly aiAgentBootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.devices.runtimes` cache tag를 무효화합니다.
     */
    readonly aiAgentDevicesRuntimes: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * agent를 삭제하고 queued/running assignment를 강제로 정리합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.agents.delete`
 * 검색용 generated 경로: `aiAgent.agents.delete`
 * 접근 예시: `riido.v2.aiAgent.agents.delete`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface DeleteAIAgentV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: DeleteAIAgentV2PathParams, options?: RiidoRequestOptions) => Promise<DeleteAgentResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<DeleteAgentResponse, DeleteAIAgentV2MutationVariables>) => ReturnType<typeof deleteAIAgentV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<DeleteAgentResponse, DeleteAIAgentV2MutationVariables>) => ReturnType<typeof deleteAIAgentV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `v2.aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly aiAgentBootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.devices.runtimes` cache tag를 무효화합니다.
     */
    readonly aiAgentDevicesRuntimes: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.agents.editability` cache tag를 무효화합니다.
     */
    readonly aiAgentAgentsEditability: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.threads` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksThreads: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignedAgentProfiles` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignedAgentProfiles: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * 할당된 task가 없을 때 agent 표시/설정 필드를 수정합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.agents.updateConfiguration`
 * 검색용 generated 경로: `aiAgent.agents.updateConfiguration`
 * 접근 예시: `riido.v2.aiAgent.agents.updateConfiguration`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface UpdateAIAgentConfigurationV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: UpdateAIAgentConfigurationV2PathParams, body: UpdateAgentConfigurationRequest, options?: RiidoRequestOptions) => Promise<AgentClientRecordResponseV2>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AgentClientRecordResponseV2, UpdateAIAgentConfigurationV2MutationVariables>) => ReturnType<typeof updateAIAgentConfigurationV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AgentClientRecordResponseV2, UpdateAIAgentConfigurationV2MutationVariables>) => ReturnType<typeof updateAIAgentConfigurationV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `v2.aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly aiAgentBootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.agents.editability` cache tag를 무효화합니다.
     */
    readonly aiAgentAgentsEditability: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 상세를 조회합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.agents.daemon.details`
 * 검색용 generated 경로: `aiAgent.agents.daemon.details`
 * 접근 예시: `riido.v2.aiAgent.agents.daemon.details`
 * cache tag: `v2.aiAgent.agents.daemon`
 */
export interface GetAIAgentDaemonV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: GetAIAgentDaemonV2PathParams, options?: RiidoRequestOptions) => Promise<DeviceDaemonDetailResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: GetAIAgentDaemonV2PathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: GetAIAgentDaemonV2PathParams, options?: RiidoQueryOptions<DeviceDaemonDetailResponse>) => ReturnType<typeof getAIAgentDaemonV2QueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: GetAIAgentDaemonV2PathParams, options?: RiidoQueryOptions<DeviceDaemonDetailResponse>) => ReturnType<typeof getAIAgentDaemonV2QueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: GetAIAgentDaemonV2PathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: GetAIAgentDaemonV2PathParams, options?: RiidoQueryOptions<DeviceDaemonDetailResponse>) => Promise<void>;
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 재시작을 요청합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.agents.daemon.restart`
 * 검색용 generated 경로: `aiAgent.agents.daemon.restart`
 * 접근 예시: `riido.v2.aiAgent.agents.daemon.restart`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface RestartAIAgentDaemonV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: RestartAIAgentDaemonV2PathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => Promise<DeviceDaemonCommandResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, RestartAIAgentDaemonV2MutationVariables>) => ReturnType<typeof restartAIAgentDaemonV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, RestartAIAgentDaemonV2MutationVariables>) => ReturnType<typeof restartAIAgentDaemonV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `v2.aiAgent.agents.daemon` cache tag를 무효화합니다.
     */
    readonly aiAgentAgentsDaemon: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.devices.runtimes` cache tag를 무효화합니다.
     */
    readonly aiAgentDevicesRuntimes: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 시작을 요청합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.agents.daemon.start`
 * 검색용 generated 경로: `aiAgent.agents.daemon.start`
 * 접근 예시: `riido.v2.aiAgent.agents.daemon.start`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface StartAIAgentDaemonV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: StartAIAgentDaemonV2PathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => Promise<DeviceDaemonCommandResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, StartAIAgentDaemonV2MutationVariables>) => ReturnType<typeof startAIAgentDaemonV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, StartAIAgentDaemonV2MutationVariables>) => ReturnType<typeof startAIAgentDaemonV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `v2.aiAgent.agents.daemon` cache tag를 무효화합니다.
     */
    readonly aiAgentAgentsDaemon: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.devices.runtimes` cache tag를 무효화합니다.
     */
    readonly aiAgentDevicesRuntimes: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 중지를 요청합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.agents.daemon.stop`
 * 검색용 generated 경로: `aiAgent.agents.daemon.stop`
 * 접근 예시: `riido.v2.aiAgent.agents.daemon.stop`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface StopAIAgentDaemonV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: StopAIAgentDaemonV2PathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => Promise<DeviceDaemonCommandResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, StopAIAgentDaemonV2MutationVariables>) => ReturnType<typeof stopAIAgentDaemonV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, StopAIAgentDaemonV2MutationVariables>) => ReturnType<typeof stopAIAgentDaemonV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `v2.aiAgent.agents.daemon` cache tag를 무효화합니다.
     */
    readonly aiAgentAgentsDaemon: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.devices.runtimes` cache tag를 무효화합니다.
     */
    readonly aiAgentDevicesRuntimes: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * 에이전트 현재 작업·큐·실행 기록·활동을 조회합니다.
 * 계약 generated path: `v2.aiAgent.agents.dashboard`
 * 검색용 generated 경로: `aiAgent.agents.dashboard`
 * 접근 예시: `riido.v2.aiAgent.agents.dashboard`
 * cache tag: `v2.agents.dashboard`
 */
export interface GetAgentDashboardV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: GetAgentDashboardV2PathParams, options?: RiidoRequestOptions) => Promise<AgentDashboardResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: GetAgentDashboardV2PathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: GetAgentDashboardV2PathParams, options?: RiidoQueryOptions<AgentDashboardResponse>) => ReturnType<typeof getAgentDashboardV2QueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: GetAgentDashboardV2PathParams, options?: RiidoQueryOptions<AgentDashboardResponse>) => ReturnType<typeof getAgentDashboardV2QueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: GetAgentDashboardV2PathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: GetAgentDashboardV2PathParams, options?: RiidoQueryOptions<AgentDashboardResponse>) => Promise<void>;
}

/**
 * client control 활성화 전에 agent 수정 가능 여부를 조회합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.agents.editability`
 * 검색용 generated 경로: `aiAgent.agents.editability`
 * 접근 예시: `riido.v2.aiAgent.agents.editability`
 * cache tag: `v2.aiAgent.agents.editability`
 */
export interface GetAIAgentEditabilityV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: GetAIAgentEditabilityV2PathParams, options?: RiidoRequestOptions) => Promise<AgentEditabilityResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: GetAIAgentEditabilityV2PathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: GetAIAgentEditabilityV2PathParams, options?: RiidoQueryOptions<AgentEditabilityResponse>) => ReturnType<typeof getAIAgentEditabilityV2QueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: GetAIAgentEditabilityV2PathParams, options?: RiidoQueryOptions<AgentEditabilityResponse>) => ReturnType<typeof getAIAgentEditabilityV2QueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: GetAIAgentEditabilityV2PathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: GetAIAgentEditabilityV2PathParams, options?: RiidoQueryOptions<AgentEditabilityResponse>) => Promise<void>;
}

/**
 * web 또는 desktop webview client의 AI Agent 설정/온보딩 초기 데이터와 v2.aiAgent.bootstrap.agents[] agent list를 조회합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.bootstrap`
 * 검색용 generated 경로: `aiAgent.bootstrap`
 * 접근 예시: `riido.v2.aiAgent.bootstrap`
 * cache tag: `v2.aiAgent.bootstrap`
 */
export interface GetAIAgentClientBootstrapV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: GetAIAgentClientBootstrapV2PathParams, options?: RiidoRequestOptions) => Promise<ClientBootstrapResponseV2>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: GetAIAgentClientBootstrapV2PathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: GetAIAgentClientBootstrapV2PathParams, options?: RiidoQueryOptions<ClientBootstrapResponseV2>) => ReturnType<typeof getAIAgentClientBootstrapV2QueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: GetAIAgentClientBootstrapV2PathParams, options?: RiidoQueryOptions<ClientBootstrapResponseV2>) => ReturnType<typeof getAIAgentClientBootstrapV2QueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: GetAIAgentClientBootstrapV2PathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: GetAIAgentClientBootstrapV2PathParams, options?: RiidoQueryOptions<ClientBootstrapResponseV2>) => Promise<void>;
}

/**
 * 같은 계정의 데스크톱 앱 마지막 접속 시각을 조회합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.desktopPresence`
 * 검색용 generated 경로: `aiAgent.desktopPresence`
 * 접근 예시: `riido.v2.aiAgent.desktopPresence`
 * cache tag: `v2.aiAgent.desktopPresence`
 */
export interface GetAIAgentDesktopPresenceV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: GetAIAgentDesktopPresenceV2PathParams, options?: RiidoRequestOptions) => Promise<AIAgentDesktopPresenceResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: GetAIAgentDesktopPresenceV2PathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: GetAIAgentDesktopPresenceV2PathParams, options?: RiidoQueryOptions<AIAgentDesktopPresenceResponse>) => ReturnType<typeof getAIAgentDesktopPresenceV2QueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: GetAIAgentDesktopPresenceV2PathParams, options?: RiidoQueryOptions<AIAgentDesktopPresenceResponse>) => ReturnType<typeof getAIAgentDesktopPresenceV2QueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: GetAIAgentDesktopPresenceV2PathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: GetAIAgentDesktopPresenceV2PathParams, options?: RiidoQueryOptions<AIAgentDesktopPresenceResponse>) => Promise<void>;
}

/**
 * 권한이 확인된 principal의 device runtime 상태를 조회합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.devices.runtimes`
 * 검색용 generated 경로: `aiAgent.devices.runtimes`
 * 접근 예시: `riido.v2.aiAgent.devices.runtimes`
 * cache tag: `v2.aiAgent.devices.runtimes`
 */
export interface ListAIAgentDeviceRuntimesV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: ListAIAgentDeviceRuntimesV2PathParams, options?: RiidoRequestOptions) => Promise<DeviceRuntimeListResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: ListAIAgentDeviceRuntimesV2PathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: ListAIAgentDeviceRuntimesV2PathParams, options?: RiidoQueryOptions<DeviceRuntimeListResponse>) => ReturnType<typeof listAIAgentDeviceRuntimesV2QueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: ListAIAgentDeviceRuntimesV2PathParams, options?: RiidoQueryOptions<DeviceRuntimeListResponse>) => ReturnType<typeof listAIAgentDeviceRuntimesV2QueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: ListAIAgentDeviceRuntimesV2PathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: ListAIAgentDeviceRuntimesV2PathParams, options?: RiidoQueryOptions<DeviceRuntimeListResponse>) => Promise<void>;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 상세를 조회합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.devices.daemon.details`
 * 검색용 generated 경로: `aiAgent.devices.daemon.details`
 * 접근 예시: `riido.v2.aiAgent.devices.daemon.details`
 * cache tag: `v2.aiAgent.devices.daemon`
 */
export interface GetAIAgentDeviceDaemonV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: GetAIAgentDeviceDaemonV2PathParams, options?: RiidoRequestOptions) => Promise<DeviceDaemonDetailResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: GetAIAgentDeviceDaemonV2PathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: GetAIAgentDeviceDaemonV2PathParams, options?: RiidoQueryOptions<DeviceDaemonDetailResponse>) => ReturnType<typeof getAIAgentDeviceDaemonV2QueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: GetAIAgentDeviceDaemonV2PathParams, options?: RiidoQueryOptions<DeviceDaemonDetailResponse>) => ReturnType<typeof getAIAgentDeviceDaemonV2QueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: GetAIAgentDeviceDaemonV2PathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: GetAIAgentDeviceDaemonV2PathParams, options?: RiidoQueryOptions<DeviceDaemonDetailResponse>) => Promise<void>;
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 재시작을 요청합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.devices.daemon.restart`
 * 검색용 generated 경로: `aiAgent.devices.daemon.restart`
 * 접근 예시: `riido.v2.aiAgent.devices.daemon.restart`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface RestartAIAgentDeviceDaemonV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: RestartAIAgentDeviceDaemonV2PathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => Promise<DeviceDaemonCommandResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, RestartAIAgentDeviceDaemonV2MutationVariables>) => ReturnType<typeof restartAIAgentDeviceDaemonV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, RestartAIAgentDeviceDaemonV2MutationVariables>) => ReturnType<typeof restartAIAgentDeviceDaemonV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `v2.aiAgent.devices.daemon` cache tag를 무효화합니다.
     */
    readonly aiAgentDevicesDaemon: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.devices.runtimes` cache tag를 무효화합니다.
     */
    readonly aiAgentDevicesRuntimes: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 시작을 요청합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.devices.daemon.start`
 * 검색용 generated 경로: `aiAgent.devices.daemon.start`
 * 접근 예시: `riido.v2.aiAgent.devices.daemon.start`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface StartAIAgentDeviceDaemonV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: StartAIAgentDeviceDaemonV2PathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => Promise<DeviceDaemonCommandResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, StartAIAgentDeviceDaemonV2MutationVariables>) => ReturnType<typeof startAIAgentDeviceDaemonV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, StartAIAgentDeviceDaemonV2MutationVariables>) => ReturnType<typeof startAIAgentDeviceDaemonV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `v2.aiAgent.devices.daemon` cache tag를 무효화합니다.
     */
    readonly aiAgentDevicesDaemon: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.devices.runtimes` cache tag를 무효화합니다.
     */
    readonly aiAgentDevicesRuntimes: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 중지를 요청합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.devices.daemon.stop`
 * 검색용 generated 경로: `aiAgent.devices.daemon.stop`
 * 접근 예시: `riido.v2.aiAgent.devices.daemon.stop`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface StopAIAgentDeviceDaemonV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: StopAIAgentDeviceDaemonV2PathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => Promise<DeviceDaemonCommandResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, StopAIAgentDeviceDaemonV2MutationVariables>) => ReturnType<typeof stopAIAgentDeviceDaemonV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<DeviceDaemonCommandResponse, StopAIAgentDeviceDaemonV2MutationVariables>) => ReturnType<typeof stopAIAgentDeviceDaemonV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `v2.aiAgent.devices.daemon` cache tag를 무효화합니다.
     */
    readonly aiAgentDevicesDaemon: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.devices.runtimes` cache tag를 무효화합니다.
     */
    readonly aiAgentDevicesRuntimes: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 목록을 조회합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.devices.daemons.list`
 * 검색용 generated 경로: `aiAgent.devices.daemons.list`
 * 접근 예시: `riido.v2.aiAgent.devices.daemons.list`
 * cache tag: `v2.aiAgent.devices.daemons`
 */
export interface ListAIAgentDeviceDaemonsV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: ListAIAgentDeviceDaemonsV2PathParams, options?: RiidoRequestOptions) => Promise<DeviceDaemonListResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: ListAIAgentDeviceDaemonsV2PathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: ListAIAgentDeviceDaemonsV2PathParams, options?: RiidoQueryOptions<DeviceDaemonListResponse>) => ReturnType<typeof listAIAgentDeviceDaemonsV2QueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: ListAIAgentDeviceDaemonsV2PathParams, options?: RiidoQueryOptions<DeviceDaemonListResponse>) => ReturnType<typeof listAIAgentDeviceDaemonsV2QueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: ListAIAgentDeviceDaemonsV2PathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: ListAIAgentDeviceDaemonsV2PathParams, options?: RiidoQueryOptions<DeviceDaemonListResponse>) => Promise<void>;
}

/**
 * editability, work status, runtime snapshot, task-thread progress에 대한 AI Agent client update를 스트리밍합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.events.stream`
 * 검색용 generated 경로: `aiAgent.events.stream`
 * 접근 예시: `riido.v2.aiAgent.events.stream`
 * cache tag: `v2.aiAgent.events.stream`
 */
export interface StreamAIAgentClientEventsV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: StreamAIAgentClientEventsV2PathParams, options?: RiidoRequestOptions) => Promise<Response>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: StreamAIAgentClientEventsV2PathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: StreamAIAgentClientEventsV2PathParams, options?: RiidoQueryOptions<Response>) => ReturnType<typeof streamAIAgentClientEventsV2QueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: StreamAIAgentClientEventsV2PathParams, options?: RiidoQueryOptions<Response>) => ReturnType<typeof streamAIAgentClientEventsV2QueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: StreamAIAgentClientEventsV2PathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: StreamAIAgentClientEventsV2PathParams, options?: RiidoQueryOptions<Response>) => Promise<void>;
}

/**
 * AI Agent 온보딩에서 사용할 서버 제공 fixture 목록을 조회합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.onboarding.fixtures`
 * 검색용 generated 경로: `aiAgent.onboarding.fixtures`
 * 접근 예시: `riido.v2.aiAgent.onboarding.fixtures`
 * cache tag: `v2.aiAgent.onboarding.fixtures`
 */
export interface ListAIAgentOnboardingFixturesV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: ListAIAgentOnboardingFixturesV2PathParams, options?: RiidoRequestOptions) => Promise<AgentOnboardingFixtureListResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: ListAIAgentOnboardingFixturesV2PathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: ListAIAgentOnboardingFixturesV2PathParams, options?: RiidoQueryOptions<AgentOnboardingFixtureListResponse>) => ReturnType<typeof listAIAgentOnboardingFixturesV2QueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: ListAIAgentOnboardingFixturesV2PathParams, options?: RiidoQueryOptions<AgentOnboardingFixtureListResponse>) => ReturnType<typeof listAIAgentOnboardingFixturesV2QueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: ListAIAgentOnboardingFixturesV2PathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: ListAIAgentOnboardingFixturesV2PathParams, options?: RiidoQueryOptions<AgentOnboardingFixtureListResponse>) => Promise<void>;
}

/**
 * 선택한 onboarding fixture를 기준으로 일반 AI agent를 생성합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.onboarding.fixtures.createAgent`
 * 검색용 generated 경로: `aiAgent.onboarding.fixtures.createAgent`
 * 접근 예시: `riido.v2.aiAgent.onboarding.fixtures.createAgent`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface CreateAIAgentFromOnboardingFixtureV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: CreateAIAgentFromOnboardingFixtureV2PathParams, body: CreateOnboardingAgentRequest, options?: RiidoRequestOptions) => Promise<AgentClientRecordResponseV2>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AgentClientRecordResponseV2, CreateAIAgentFromOnboardingFixtureV2MutationVariables>) => ReturnType<typeof createAIAgentFromOnboardingFixtureV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AgentClientRecordResponseV2, CreateAIAgentFromOnboardingFixtureV2MutationVariables>) => ReturnType<typeof createAIAgentFromOnboardingFixtureV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `v2.aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly aiAgentBootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.devices.runtimes` cache tag를 무효화합니다.
     */
    readonly aiAgentDevicesRuntimes: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * AI agent 프로필 썸네일 업로드 intent를 발급합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.profileThumbnails.uploads.create`
 * 검색용 generated 경로: `aiAgent.profileThumbnails.uploads.create`
 * 접근 예시: `riido.v2.aiAgent.profileThumbnails.uploads.create`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface CreateAIAgentProfileThumbnailUploadV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: CreateAIAgentProfileThumbnailUploadV2PathParams, body: CreateAgentProfileThumbnailUploadRequest, options?: RiidoRequestOptions) => Promise<AgentProfileThumbnailUploadResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AgentProfileThumbnailUploadResponse, CreateAIAgentProfileThumbnailUploadV2MutationVariables>) => ReturnType<typeof createAIAgentProfileThumbnailUploadV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AgentProfileThumbnailUploadResponse, CreateAIAgentProfileThumbnailUploadV2MutationVariables>) => ReturnType<typeof createAIAgentProfileThumbnailUploadV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
  };
}

/**
 * 실행에서 읽은 자료 기록을 현재 viewer 권한으로 조회합니다.
 * 계약 generated path: `v2.aiAgent.runs.reads`
 * 검색용 generated 경로: `aiAgent.runs.reads`
 * 접근 예시: `riido.v2.aiAgent.runs.reads`
 * cache tag: `v2.runs.reads`
 */
export interface ListAIAgentRunReadsV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: ListAIAgentRunReadsV2PathParams, options?: RiidoRequestOptions) => Promise<AIAgentRunReadsResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: ListAIAgentRunReadsV2PathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: ListAIAgentRunReadsV2PathParams, options?: RiidoQueryOptions<AIAgentRunReadsResponse>) => ReturnType<typeof listAIAgentRunReadsV2QueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: ListAIAgentRunReadsV2PathParams, options?: RiidoQueryOptions<AIAgentRunReadsResponse>) => ReturnType<typeof listAIAgentRunReadsV2QueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: ListAIAgentRunReadsV2PathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: ListAIAgentRunReadsV2PathParams, options?: RiidoQueryOptions<AIAgentRunReadsResponse>) => Promise<void>;
}

/**
 * workspace task/card에서 기존 active profile 힌트와 지속 Agent 참여자를 별도 맵으로 조회합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.tasks.assignedAgentProfiles`
 * 검색용 generated 경로: `aiAgent.tasks.assignedAgentProfiles`
 * 접근 예시: `riido.v2.aiAgent.tasks.assignedAgentProfiles`
 * cache tag: `v2.aiAgent.tasks.assignedAgentProfiles`
 */
export interface ListWorkspaceAssignedAgentProfilesV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: ListWorkspaceAssignedAgentProfilesV2PathParams, options?: RiidoRequestOptions) => Promise<AssignedAgentProfileMapResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: ListWorkspaceAssignedAgentProfilesV2PathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: ListWorkspaceAssignedAgentProfilesV2PathParams, options?: RiidoQueryOptions<AssignedAgentProfileMapResponse>) => ReturnType<typeof listWorkspaceAssignedAgentProfilesV2QueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: ListWorkspaceAssignedAgentProfilesV2PathParams, options?: RiidoQueryOptions<AssignedAgentProfileMapResponse>) => ReturnType<typeof listWorkspaceAssignedAgentProfilesV2QueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: ListWorkspaceAssignedAgentProfilesV2PathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: ListWorkspaceAssignedAgentProfilesV2PathParams, options?: RiidoQueryOptions<AssignedAgentProfileMapResponse>) => Promise<void>;
}

/**
 * task에 AI agent를 additive 방식으로 배정합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.tasks.agentAssignments.create`
 * 검색용 generated 경로: `aiAgent.tasks.agentAssignments.create`
 * 접근 예시: `riido.v2.aiAgent.tasks.agentAssignments.create`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface CreateAIAgentTaskAgentAssignmentV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: CreateAIAgentTaskAgentAssignmentV2PathParams, body: AssignAIAgentTaskRequest, options?: RiidoRequestOptions) => Promise<AIAgentTaskActionResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, CreateAIAgentTaskAgentAssignmentV2MutationVariables>) => ReturnType<typeof createAIAgentTaskAgentAssignmentV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, CreateAIAgentTaskAgentAssignmentV2MutationVariables>) => ReturnType<typeof createAIAgentTaskAgentAssignmentV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `v2.aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly aiAgentBootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.threads` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksThreads: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignedAgentProfiles` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignedAgentProfiles: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.threadStreamSubscription` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksThreadStreamSubscription: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * task의 특정 AI Agent 참여자를 제거하고 해당 Agent의 관측 active 실행을 모두 중단합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.tasks.agentAssignments.delete`
 * 검색용 generated 경로: `aiAgent.tasks.agentAssignments.delete`
 * 접근 예시: `riido.v2.aiAgent.tasks.agentAssignments.delete`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface DeleteAIAgentTaskAgentAssignmentV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: DeleteAIAgentTaskAgentAssignmentV2PathParams, body: DeleteAIAgentTaskAgentAssignmentRequest, options?: RiidoRequestOptions) => Promise<AIAgentTaskActionResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, DeleteAIAgentTaskAgentAssignmentV2MutationVariables>) => ReturnType<typeof deleteAIAgentTaskAgentAssignmentV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, DeleteAIAgentTaskAgentAssignmentV2MutationVariables>) => ReturnType<typeof deleteAIAgentTaskAgentAssignmentV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `v2.aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly aiAgentBootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.threads` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksThreads: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignedAgentProfiles` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignedAgentProfiles: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.threadStreamSubscription` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksThreadStreamSubscription: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * task의 특정 AI agent 작업을 agent_id 기준으로 중단합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.tasks.agentAssignments.stop`
 * 검색용 generated 경로: `aiAgent.tasks.agentAssignments.stop`
 * 접근 예시: `riido.v2.aiAgent.tasks.agentAssignments.stop`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface StopAIAgentTaskAgentAssignmentV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: StopAIAgentTaskAgentAssignmentV2PathParams, options?: RiidoRequestOptions) => Promise<AIAgentTaskActionResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, StopAIAgentTaskAgentAssignmentV2MutationVariables>) => ReturnType<typeof stopAIAgentTaskAgentAssignmentV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, StopAIAgentTaskAgentAssignmentV2MutationVariables>) => ReturnType<typeof stopAIAgentTaskAgentAssignmentV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `v2.aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly aiAgentBootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.threads` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksThreads: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignedAgentProfiles` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignedAgentProfiles: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.threadStreamSubscription` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksThreadStreamSubscription: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * task participant dropdown에서 할당 가능한 agent 목록을 조회합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.tasks.assignableAgents`
 * 검색용 generated 경로: `aiAgent.tasks.assignableAgents`
 * 접근 예시: `riido.v2.aiAgent.tasks.assignableAgents`
 * cache tag: `v2.aiAgent.tasks.assignableAgents`
 */
export interface ListAIAgentTaskAssignableAgentsV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: ListAIAgentTaskAssignableAgentsV2PathParams, options?: RiidoRequestOptions) => Promise<AgentClientListResponseV2>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: ListAIAgentTaskAssignableAgentsV2PathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: ListAIAgentTaskAssignableAgentsV2PathParams, options?: RiidoQueryOptions<AgentClientListResponseV2>) => ReturnType<typeof listAIAgentTaskAssignableAgentsV2QueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: ListAIAgentTaskAssignableAgentsV2PathParams, options?: RiidoQueryOptions<AgentClientListResponseV2>) => ReturnType<typeof listAIAgentTaskAssignableAgentsV2QueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: ListAIAgentTaskAssignableAgentsV2PathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: ListAIAgentTaskAssignableAgentsV2PathParams, options?: RiidoQueryOptions<AgentClientListResponseV2>) => Promise<void>;
}

/**
 * task participant에서 AI agent를 제거하고 작업을 중단합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.tasks.unassign`
 * 검색용 generated 경로: `aiAgent.tasks.unassign`
 * 접근 예시: `riido.v2.aiAgent.tasks.unassign`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface UnassignAIAgentTaskV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: UnassignAIAgentTaskV2PathParams, body: UnassignAIAgentTaskRequest, options?: RiidoRequestOptions) => Promise<AIAgentTaskActionResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, UnassignAIAgentTaskV2MutationVariables>) => ReturnType<typeof unassignAIAgentTaskV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, UnassignAIAgentTaskV2MutationVariables>) => ReturnType<typeof unassignAIAgentTaskV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `v2.aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly aiAgentBootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.threads` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksThreads: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignedAgentProfiles` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignedAgentProfiles: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * task participant dropdown에서 AI agent를 배정합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.tasks.assign`
 * 검색용 generated 경로: `aiAgent.tasks.assign`
 * 접근 예시: `riido.v2.aiAgent.tasks.assign`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface AssignAIAgentTaskV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: AssignAIAgentTaskV2PathParams, body: AssignAIAgentTaskRequest, options?: RiidoRequestOptions) => Promise<AIAgentTaskActionResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, AssignAIAgentTaskV2MutationVariables>) => ReturnType<typeof assignAIAgentTaskV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, AssignAIAgentTaskV2MutationVariables>) => ReturnType<typeof assignAIAgentTaskV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `v2.aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly aiAgentBootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.threads` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksThreads: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignedAgentProfiles` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignedAgentProfiles: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * 호환 task comment route로 AI agent에게 메시지를 전달합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.tasks.submitComment`
 * 검색용 generated 경로: `aiAgent.tasks.submitComment`
 * 접근 예시: `riido.v2.aiAgent.tasks.submitComment`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface SubmitAIAgentTaskCommentV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: SubmitAIAgentTaskCommentV2PathParams, body: SubmitAIAgentTaskCommentRequest, options?: RiidoRequestOptions) => Promise<AIAgentTaskActionResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, SubmitAIAgentTaskCommentV2MutationVariables>) => ReturnType<typeof submitAIAgentTaskCommentV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, SubmitAIAgentTaskCommentV2MutationVariables>) => ReturnType<typeof submitAIAgentTaskCommentV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `v2.aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly aiAgentBootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.threads` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksThreads: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignedAgentProfiles` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignedAgentProfiles: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * 온보딩 첫 작업 완료 결과를 task에 기록합니다. 실행 배정을 만들지 않습니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.tasks.onboardingCompletion.create`
 * 검색용 generated 경로: `aiAgent.tasks.onboardingCompletion.create`
 * 접근 예시: `riido.v2.aiAgent.tasks.onboardingCompletion.create`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface CompleteAIAgentOnboardingTaskV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: CompleteAIAgentOnboardingTaskV2PathParams, body: CompleteAIAgentOnboardingTaskRequest, options?: RiidoRequestOptions) => Promise<AIAgentTaskActionResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, CompleteAIAgentOnboardingTaskV2MutationVariables>) => ReturnType<typeof completeAIAgentOnboardingTaskV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, CompleteAIAgentOnboardingTaskV2MutationVariables>) => ReturnType<typeof completeAIAgentOnboardingTaskV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `v2.aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly aiAgentBootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.threads` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksThreads: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignedAgentProfiles` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignedAgentProfiles: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.threadStreamSubscription` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksThreadStreamSubscription: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v3.aiAgent.tasks.threads` cache tag를 무효화합니다.
     */
    readonly v3AiAgentTasksThreads: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * task thread의 stop action으로 AI agent 작업을 중단합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.tasks.stop`
 * 검색용 generated 경로: `aiAgent.tasks.stop`
 * 접근 예시: `riido.v2.aiAgent.tasks.stop`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface StopAIAgentTaskV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: StopAIAgentTaskV2PathParams, body: StopAIAgentTaskRequest, options?: RiidoRequestOptions) => Promise<AIAgentTaskActionResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, StopAIAgentTaskV2MutationVariables>) => ReturnType<typeof stopAIAgentTaskV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, StopAIAgentTaskV2MutationVariables>) => ReturnType<typeof stopAIAgentTaskV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `v2.aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly aiAgentBootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.threads` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksThreads: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignedAgentProfiles` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignedAgentProfiles: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * task의 여러 active AI Agent thread를 하나의 SSE stream으로 구독하기 위한 filter handoff를 조회합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.tasks.threadStreamSubscription`
 * 검색용 generated 경로: `aiAgent.tasks.threadStreamSubscription`
 * 접근 예시: `riido.v2.aiAgent.tasks.threadStreamSubscription`
 * cache tag: `v2.aiAgent.tasks.threadStreamSubscription`
 */
export interface GetAIAgentTaskThreadStreamSubscriptionV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: GetAIAgentTaskThreadStreamSubscriptionV2PathParams, options?: RiidoRequestOptions) => Promise<AIAgentTaskThreadStreamSubscriptionResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: GetAIAgentTaskThreadStreamSubscriptionV2PathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: GetAIAgentTaskThreadStreamSubscriptionV2PathParams, options?: RiidoQueryOptions<AIAgentTaskThreadStreamSubscriptionResponse>) => ReturnType<typeof getAIAgentTaskThreadStreamSubscriptionV2QueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: GetAIAgentTaskThreadStreamSubscriptionV2PathParams, options?: RiidoQueryOptions<AIAgentTaskThreadStreamSubscriptionResponse>) => ReturnType<typeof getAIAgentTaskThreadStreamSubscriptionV2QueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: GetAIAgentTaskThreadStreamSubscriptionV2PathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: GetAIAgentTaskThreadStreamSubscriptionV2PathParams, options?: RiidoQueryOptions<AIAgentTaskThreadStreamSubscriptionResponse>) => Promise<void>;
}

/**
 * active stream link가 있을 때만 이어서 연결할 수 있도록 AI Agent task thread 목록을 조회합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.tasks.threads`
 * 검색용 generated 경로: `aiAgent.tasks.threads`
 * 접근 예시: `riido.v2.aiAgent.tasks.threads`
 * cache tag: `v2.aiAgent.tasks.threads`
 */
export interface ListAIAgentTaskThreadsV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: ListAIAgentTaskThreadsV2PathParams, options?: RiidoRequestOptions) => Promise<AIAgentTaskThreadCollectionResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: ListAIAgentTaskThreadsV2PathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: ListAIAgentTaskThreadsV2PathParams, options?: RiidoQueryOptions<AIAgentTaskThreadCollectionResponse>) => ReturnType<typeof listAIAgentTaskThreadsV2QueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: ListAIAgentTaskThreadsV2PathParams, options?: RiidoQueryOptions<AIAgentTaskThreadCollectionResponse>) => ReturnType<typeof listAIAgentTaskThreadsV2QueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: ListAIAgentTaskThreadsV2PathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: ListAIAgentTaskThreadsV2PathParams, options?: RiidoQueryOptions<AIAgentTaskThreadCollectionResponse>) => Promise<void>;
}

/**
 * task thread message로 AI agent에게 다음 작업 지시를 전달합니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.tasks.threadMessages.create`
 * 검색용 generated 경로: `aiAgent.tasks.threadMessages.create`
 * 접근 예시: `riido.v2.aiAgent.tasks.threadMessages.create`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface CreateAIAgentTaskThreadMessageV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: CreateAIAgentTaskThreadMessageV2PathParams, body: CreateAIAgentTaskThreadMessageRequest, options?: RiidoRequestOptions) => Promise<AIAgentTaskActionResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, CreateAIAgentTaskThreadMessageV2MutationVariables>) => ReturnType<typeof createAIAgentTaskThreadMessageV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AIAgentTaskActionResponse, CreateAIAgentTaskThreadMessageV2MutationVariables>) => ReturnType<typeof createAIAgentTaskThreadMessageV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `v2.aiAgent.bootstrap` cache tag를 무효화합니다.
     */
    readonly aiAgentBootstrap: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignableAgents` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignableAgents: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.threads` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksThreads: (queryClient: QueryClient) => Promise<void>;
    /**
     * `v2.aiAgent.tasks.assignedAgentProfiles` cache tag를 무효화합니다.
     */
    readonly aiAgentTasksAssignedAgentProfiles: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * task thread message에 사람 멤버의 emoji reaction을 남깁니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.tasks.threadMessages.reactions.add`
 * 검색용 generated 경로: `aiAgent.tasks.threadMessages.reactions.add`
 * 접근 예시: `riido.v2.aiAgent.tasks.threadMessages.reactions.add`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface AddAIAgentTaskThreadMessageReactionV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: AddAIAgentTaskThreadMessageReactionV2PathParams, body: AddAIAgentTaskThreadMessageReactionRequest, options?: RiidoRequestOptions) => Promise<AIAgentTaskThreadMessageReactionsResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AIAgentTaskThreadMessageReactionsResponse, AddAIAgentTaskThreadMessageReactionV2MutationVariables>) => ReturnType<typeof addAIAgentTaskThreadMessageReactionV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AIAgentTaskThreadMessageReactionsResponse, AddAIAgentTaskThreadMessageReactionV2MutationVariables>) => ReturnType<typeof addAIAgentTaskThreadMessageReactionV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `v3.aiAgent.tasks.threads` cache tag를 무효화합니다.
     */
    readonly v3AiAgentTasksThreads: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * task thread message에서 사람 멤버 자신의 emoji reaction을 지웁니다 (v2 workspace-scoped)
 * 계약 generated path: `v2.aiAgent.tasks.threadMessages.reactions.delete`
 * 검색용 generated 경로: `aiAgent.tasks.threadMessages.reactions.delete`
 * 접근 예시: `riido.v2.aiAgent.tasks.threadMessages.reactions.delete`
 * 자동 무효화는 하지 않습니다. 화면 정책에 맞춰 invalidates helper를 명시적으로 호출합니다.
 */
export interface DeleteAIAgentTaskThreadMessageReactionV2Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: DeleteAIAgentTaskThreadMessageReactionV2PathParams, options?: RiidoRequestOptions) => Promise<AIAgentTaskThreadMessageReactionsResponse>;
  /**
   * 이 mutation을 구분하는 key입니다.
   */
  readonly mutationKey: () => readonly unknown[];
  /**
   * useMutation에 전달할 수 있는 mutation option입니다.
   */
  readonly mutation: (options?: RiidoMutationOptions<AIAgentTaskThreadMessageReactionsResponse, DeleteAIAgentTaskThreadMessageReactionV2MutationVariables>) => ReturnType<typeof deleteAIAgentTaskThreadMessageReactionV2MutationOptions>;
  /**
   * mutation과 동일합니다. React Query API에 명시적으로 넘길 때 사용합니다.
   */
  readonly mutationOptions: (options?: RiidoMutationOptions<AIAgentTaskThreadMessageReactionsResponse, DeleteAIAgentTaskThreadMessageReactionV2MutationVariables>) => ReturnType<typeof deleteAIAgentTaskThreadMessageReactionV2MutationOptions>;
  /**
   * 이 command 이후 client가 선택적으로 무효화할 수 있는 cache helper입니다.
   */
  readonly invalidates: {
    /**
     * `v3.aiAgent.tasks.threads` cache tag를 무효화합니다.
     */
    readonly v3AiAgentTasksThreads: (queryClient: QueryClient) => Promise<void>;
    /**
     * 선언된 모든 cache tag를 한 번에 무효화합니다.
     */
    readonly all: (queryClient: QueryClient) => Promise<void[]>;
  };
}

/**
 * AI Agent task thread를 user/agent/progress message history로 조회합니다 (v3 workspace-scoped)
 * 계약 generated path: `v3.aiAgent.tasks.threads`
 * 검색용 generated 경로: `aiAgent.tasks.threads`
 * 접근 예시: `riido.v3.aiAgent.tasks.threads`
 * cache tag: `v3.aiAgent.tasks.threads`
 */
export interface ListAIAgentTaskThreadHistoryV3Endpoint {
  /**
   * HTTP 요청을 직접 실행합니다.
   */
  readonly request: (params: ListAIAgentTaskThreadHistoryV3PathParams, options?: RiidoRequestOptions) => Promise<AIAgentTaskThreadHistoryCollectionResponse>;
  /**
   * 이 endpoint cache 전체를 가리키는 root query key입니다.
   */
  readonly queryKeyRoot: () => readonly unknown[];
  /**
   * 특정 호출을 가리키는 query key입니다.
   */
  readonly queryKey: (params: ListAIAgentTaskThreadHistoryV3PathParams) => readonly unknown[];
  /**
   * useQuery에 전달할 수 있는 query option입니다.
   */
  readonly query: (params: ListAIAgentTaskThreadHistoryV3PathParams, options?: RiidoQueryOptions<AIAgentTaskThreadHistoryCollectionResponse>) => ReturnType<typeof listAIAgentTaskThreadHistoryV3QueryOptions>;
  /**
   * query와 동일합니다. prefetchQuery 등 명시적인 React Query API에 넘길 때 사용합니다.
   */
  readonly queryOptions: (params: ListAIAgentTaskThreadHistoryV3PathParams, options?: RiidoQueryOptions<AIAgentTaskThreadHistoryCollectionResponse>) => ReturnType<typeof listAIAgentTaskThreadHistoryV3QueryOptions>;
  /**
   * 특정 query key만 무효화합니다. 화면 정책에 맞춰 client 코드가 호출 여부를 결정합니다.
   */
  readonly invalidate: (queryClient: QueryClient, params: ListAIAgentTaskThreadHistoryV3PathParams) => Promise<void>;
  /**
   * 이 endpoint의 root cache tag 전체를 무효화합니다.
   */
  readonly invalidateAll: (queryClient: QueryClient) => Promise<void>;
  /**
   * 현재 endpoint를 prefetch합니다.
   */
  readonly prefetch: (queryClient: QueryClient, params: ListAIAgentTaskThreadHistoryV3PathParams, options?: RiidoQueryOptions<AIAgentTaskThreadHistoryCollectionResponse>) => Promise<void>;
}

/**
 * agent visibility/access 권한을 통해 해당 agent에 연결된 desktop local daemon 상세와 제어 command를 다루는 namespace입니다.
 */
export interface RiidoAIAgentAgentsDaemonNamespace {
  /**
   * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 상세를 조회합니다
   * 계약 generated path: `aiAgent.agents.daemon.details`
   * 검색용 generated 경로: `agents.daemon.details`
   * 접근 예시: `riido.aiAgent.agents.daemon.details`
   * cache tag: `aiAgent.agents.daemon`
   */
  readonly details: GetAIAgentDaemonEndpoint;
  /**
   * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 재시작을 요청합니다
   * 계약 generated path: `aiAgent.agents.daemon.restart`
   * 검색용 generated 경로: `agents.daemon.restart`
   * 접근 예시: `riido.aiAgent.agents.daemon.restart`
   * invalidates: `aiAgent.agents.daemon`, `aiAgent.devices.runtimes`
   */
  readonly restart: RestartAIAgentDaemonEndpoint;
  /**
   * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 시작을 요청합니다
   * 계약 generated path: `aiAgent.agents.daemon.start`
   * 검색용 generated 경로: `agents.daemon.start`
   * 접근 예시: `riido.aiAgent.agents.daemon.start`
   * invalidates: `aiAgent.agents.daemon`, `aiAgent.devices.runtimes`
   */
  readonly start: StartAIAgentDaemonEndpoint;
  /**
   * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 중지를 요청합니다
   * 계약 generated path: `aiAgent.agents.daemon.stop`
   * 검색용 generated 경로: `agents.daemon.stop`
   * 접근 예시: `riido.aiAgent.agents.daemon.stop`
   * invalidates: `aiAgent.agents.daemon`, `aiAgent.devices.runtimes`
   */
  readonly stop: StopAIAgentDaemonEndpoint;
}

/**
 * agent 설정과 mutation을 다루는 namespace입니다. agent 이름은 중복될 수 있고 assigned task가 있으면 수정할 수 없습니다.
 */
export interface RiidoAIAgentAgentsNamespace {
  /**
   * Figma agent 추가 화면에서 AI agent 설정을 생성합니다
   * 계약 generated path: `aiAgent.agents.create`
   * 검색용 generated 경로: `agents.create`
   * 접근 예시: `riido.aiAgent.agents.create`
   * invalidates: `aiAgent.bootstrap`, `aiAgent.devices.runtimes`, `aiAgent.tasks.assignableAgents`
   */
  readonly create: CreateAIAgentEndpoint;
  /**
   * agent visibility/access 권한을 통해 해당 agent에 연결된 desktop local daemon 상세와 제어 command를 다루는 namespace입니다.
   */
  readonly daemon: RiidoAIAgentAgentsDaemonNamespace;
  /**
   * 에이전트 현재 작업·큐·실행 기록·활동을 조회합니다.
   * 계약 generated path: `aiAgent.agents.dashboard`
   * 검색용 generated 경로: `agents.dashboard`
   * 접근 예시: `riido.aiAgent.agents.dashboard`
   * cache tag: `aiAgent.agents.dashboard`
   */
  readonly dashboard: GetAgentDashboardEndpoint;
  /**
   * agent를 삭제하고 queued/running assignment를 강제로 정리합니다
   * 계약 generated path: `aiAgent.agents.delete`
   * 검색용 generated 경로: `agents.delete`
   * 접근 예시: `riido.aiAgent.agents.delete`
   * invalidates: `aiAgent.bootstrap`, `aiAgent.devices.runtimes`, `aiAgent.agents.editability`, `aiAgent.tasks.assignableAgents`, `aiAgent.tasks.threads`
   */
  readonly delete: DeleteAIAgentEndpoint;
  /**
   * client control 활성화 전에 agent 수정 가능 여부를 조회합니다
   * 계약 generated path: `aiAgent.agents.editability`
   * 검색용 generated 경로: `agents.editability`
   * 접근 예시: `riido.aiAgent.agents.editability`
   * cache tag: `aiAgent.agents.editability`
   */
  readonly editability: GetAIAgentEditabilityEndpoint;
  /**
   * 할당된 task가 없을 때 agent 표시/설정 필드를 수정합니다
   * 계약 generated path: `aiAgent.agents.updateConfiguration`
   * 검색용 generated 경로: `agents.updateConfiguration`
   * 접근 예시: `riido.aiAgent.agents.updateConfiguration`
   * invalidates: `aiAgent.bootstrap`, `aiAgent.agents.editability`, `aiAgent.tasks.assignableAgents`
   */
  readonly updateConfiguration: UpdateAIAgentConfigurationEndpoint;
}

/**
 * aiAgent.devices.daemon namespace입니다.
 */
export interface RiidoAIAgentDevicesDaemonNamespace {
  /**
   * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 상세를 조회합니다
   * 계약 generated path: `aiAgent.devices.daemon.details`
   * 검색용 generated 경로: `devices.daemon.details`
   * 접근 예시: `riido.aiAgent.devices.daemon.details`
   * cache tag: `aiAgent.devices.daemon`
   */
  readonly details: GetAIAgentDeviceDaemonEndpoint;
  /**
   * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 재시작을 요청합니다
   * 계약 generated path: `aiAgent.devices.daemon.restart`
   * 검색용 generated 경로: `devices.daemon.restart`
   * 접근 예시: `riido.aiAgent.devices.daemon.restart`
   * invalidates: `aiAgent.devices.daemon`, `aiAgent.devices.runtimes`
   */
  readonly restart: RestartAIAgentDeviceDaemonEndpoint;
  /**
   * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 시작을 요청합니다
   * 계약 generated path: `aiAgent.devices.daemon.start`
   * 검색용 generated 경로: `devices.daemon.start`
   * 접근 예시: `riido.aiAgent.devices.daemon.start`
   * invalidates: `aiAgent.devices.daemon`, `aiAgent.devices.runtimes`
   */
  readonly start: StartAIAgentDeviceDaemonEndpoint;
  /**
   * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 중지를 요청합니다
   * 계약 generated path: `aiAgent.devices.daemon.stop`
   * 검색용 generated 경로: `devices.daemon.stop`
   * 접근 예시: `riido.aiAgent.devices.daemon.stop`
   * invalidates: `aiAgent.devices.daemon`, `aiAgent.devices.runtimes`
   */
  readonly stop: StopAIAgentDeviceDaemonEndpoint;
}

/**
 * aiAgent.devices.daemons namespace입니다.
 */
export interface RiidoAIAgentDevicesDaemonsNamespace {
  /**
   * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 목록을 조회합니다
   * 계약 generated path: `aiAgent.devices.daemons.list`
   * 검색용 generated 경로: `devices.daemons.list`
   * 접근 예시: `riido.aiAgent.devices.daemons.list`
   * cache tag: `aiAgent.devices.daemons`
   */
  readonly list: ListAIAgentDeviceDaemonsEndpoint;
}

/**
 * device와 runtime 상태를 다루는 namespace입니다.
 */
export interface RiidoAIAgentDevicesNamespace {
  /**
   * aiAgent.devices.daemon namespace입니다.
   */
  readonly daemon: RiidoAIAgentDevicesDaemonNamespace;
  /**
   * aiAgent.devices.daemons namespace입니다.
   */
  readonly daemons: RiidoAIAgentDevicesDaemonsNamespace;
  /**
   * 권한이 확인된 principal의 device runtime 상태를 조회합니다
   * 계약 generated path: `aiAgent.devices.runtimes`
   * 검색용 generated 경로: `devices.runtimes`
   * 접근 예시: `riido.aiAgent.devices.runtimes`
   * cache tag: `aiAgent.devices.runtimes`
   */
  readonly runtimes: ListAIAgentDeviceRuntimesEndpoint;
}

/**
 * client가 SSE로 수신하는 상태 변경 stream namespace입니다.
 */
export interface RiidoAIAgentEventsNamespace {
  /**
   * editability, work status, runtime snapshot, task-thread progress에 대한 AI Agent client update를 스트리밍합니다
   * 계약 generated path: `aiAgent.events.stream`
   * 검색용 generated 경로: `events.stream`
   * 접근 예시: `riido.aiAgent.events.stream`
   * cache tag: `aiAgent.events.stream`
   */
  readonly stream: StreamAIAgentClientEventsEndpoint;
}

/**
 * 리도, 영실, 홍도, 지원처럼 제품이 제공하는 고정 onboarding fixture 목록과 fixture 기반 agent 생성 진입점입니다.
 */
export interface RiidoAIAgentOnboardingFixturesNamespace extends ListAIAgentOnboardingFixturesEndpoint {
  /**
   * 선택한 onboarding fixture를 기준으로 일반 AI agent를 생성합니다
   * 계약 generated path: `aiAgent.onboarding.fixtures.createAgent`
   * 검색용 generated 경로: `onboarding.fixtures.createAgent`
   * 접근 예시: `riido.aiAgent.onboarding.fixtures.createAgent`
   * invalidates: `aiAgent.bootstrap`, `aiAgent.devices.runtimes`, `aiAgent.tasks.assignableAgents`
   */
  readonly createAgent: CreateAIAgentFromOnboardingFixtureEndpoint;
}

/**
 * AI Agent 온보딩에서 필요한 서버 제공 초기값을 다루는 namespace입니다. 템플릿 엔티티를 만들거나 관리하지 않습니다.
 */
export interface RiidoAIAgentOnboardingNamespace {
  /**
   * 리도, 영실, 홍도, 지원처럼 제품이 제공하는 고정 onboarding fixture 목록과 fixture 기반 agent 생성 진입점입니다.
   */
  readonly fixtures: RiidoAIAgentOnboardingFixturesNamespace;
}

/**
 * aiAgent.profileThumbnails.uploads namespace입니다.
 */
export interface RiidoAIAgentProfileThumbnailsUploadsNamespace {
  /**
   * AI agent 프로필 썸네일 업로드 intent를 발급합니다
   * 계약 generated path: `aiAgent.profileThumbnails.uploads.create`
   * 검색용 generated 경로: `profileThumbnails.uploads.create`
   * 접근 예시: `riido.aiAgent.profileThumbnails.uploads.create`
   */
  readonly create: CreateAIAgentProfileThumbnailUploadEndpoint;
}

/**
 * aiAgent.profileThumbnails namespace입니다.
 */
export interface RiidoAIAgentProfileThumbnailsNamespace {
  /**
   * aiAgent.profileThumbnails.uploads namespace입니다.
   */
  readonly uploads: RiidoAIAgentProfileThumbnailsUploadsNamespace;
}

/**
 * 실행별 읽기 자료의 현재 viewer 권한 필터링 이력입니다.
 */
export interface RiidoAIAgentRunsNamespace {
  /**
   * 실행에서 읽은 자료 기록을 현재 viewer 권한으로 조회합니다.
   * 계약 generated path: `aiAgent.runs.reads`
   * 검색용 generated 경로: `runs.reads`
   * 접근 예시: `riido.aiAgent.runs.reads`
   * cache tag: `v1.runs.reads`
   */
  readonly reads: ListAIAgentRunReadsEndpoint;
}

/**
 * task thread에 사용자가 다음 작업 지시를 남기는 정식 message command namespace입니다. Figma의 댓글 표현은 이 thread message로 투영됩니다.
 */
export interface RiidoAIAgentTasksThreadMessagesNamespace {
  /**
   * task thread message로 AI agent에게 다음 작업 지시를 전달합니다
   * 계약 generated path: `aiAgent.tasks.threadMessages.create`
   * 검색용 generated 경로: `tasks.threadMessages.create`
   * 접근 예시: `riido.aiAgent.tasks.threadMessages.create`
   * invalidates: `aiAgent.bootstrap`, `aiAgent.tasks.assignableAgents`, `aiAgent.tasks.threads`
   */
  readonly create: CreateAIAgentTaskThreadMessageEndpoint;
}

/**
 * task thread에서 AI Agent assignment, thread message, compatibility comment action을 다루는 namespace입니다.
 */
export interface RiidoAIAgentTasksNamespace {
  /**
   * task participant dropdown에서 AI agent를 배정합니다
   * 계약 generated path: `aiAgent.tasks.assign`
   * 검색용 generated 경로: `tasks.assign`
   * 접근 예시: `riido.aiAgent.tasks.assign`
   * invalidates: `aiAgent.bootstrap`, `aiAgent.tasks.assignableAgents`, `aiAgent.tasks.threads`
   */
  readonly assign: AssignAIAgentTaskEndpoint;
  /**
   * task participant dropdown에서 할당 가능한 agent 목록을 조회합니다
   * 계약 generated path: `aiAgent.tasks.assignableAgents`
   * 검색용 generated 경로: `tasks.assignableAgents`
   * 접근 예시: `riido.aiAgent.tasks.assignableAgents`
   * cache tag: `aiAgent.tasks.assignableAgents`
   */
  readonly assignableAgents: ListAIAgentTaskAssignableAgentsEndpoint;
  /**
   * task thread의 stop action으로 AI agent 작업을 중단합니다
   * 계약 generated path: `aiAgent.tasks.stop`
   * 검색용 generated 경로: `tasks.stop`
   * 접근 예시: `riido.aiAgent.tasks.stop`
   * invalidates: `aiAgent.bootstrap`, `aiAgent.tasks.assignableAgents`, `aiAgent.tasks.threads`
   */
  readonly stop: StopAIAgentTaskEndpoint;
  /**
   * 호환 task comment route로 AI agent에게 메시지를 전달합니다
   * 계약 generated path: `aiAgent.tasks.submitComment`
   * 검색용 generated 경로: `tasks.submitComment`
   * 접근 예시: `riido.aiAgent.tasks.submitComment`
   * invalidates: `aiAgent.bootstrap`, `aiAgent.tasks.assignableAgents`, `aiAgent.tasks.threads`
   */
  readonly submitComment: SubmitAIAgentTaskCommentEndpoint;
  /**
   * task thread에 사용자가 다음 작업 지시를 남기는 정식 message command namespace입니다. Figma의 댓글 표현은 이 thread message로 투영됩니다.
   */
  readonly threadMessages: RiidoAIAgentTasksThreadMessagesNamespace;
  /**
   * active stream link가 있을 때만 이어서 연결할 수 있도록 AI Agent task thread 목록을 조회합니다
   * 계약 generated path: `aiAgent.tasks.threads`
   * 검색용 generated 경로: `tasks.threads`
   * 접근 예시: `riido.aiAgent.tasks.threads`
   * cache tag: `aiAgent.tasks.threads`
   */
  readonly threads: ListAIAgentTaskThreadsEndpoint;
  /**
   * task participant에서 AI agent를 제거하고 작업을 중단합니다
   * 계약 generated path: `aiAgent.tasks.unassign`
   * 검색용 generated 경로: `tasks.unassign`
   * 접근 예시: `riido.aiAgent.tasks.unassign`
   * invalidates: `aiAgent.bootstrap`, `aiAgent.tasks.assignableAgents`, `aiAgent.tasks.threads`
   */
  readonly unassign: UnassignAIAgentTaskEndpoint;
}

/**
 * AI Agent client API module입니다. 화면 구성을 소유하지 않고, client가 화면을 구성할 때 필요한 API 의미, 정책, lifecycle, cache 관계를 제공합니다.
 */
export interface RiidoAIAgentModule {
  /**
   * agent 설정과 mutation을 다루는 namespace입니다. agent 이름은 중복될 수 있고 assigned task가 있으면 수정할 수 없습니다.
   */
  readonly agents: RiidoAIAgentAgentsNamespace;
  /**
   * web 또는 desktop webview client의 AI Agent 설정/온보딩 초기 데이터와 bootstrap.agents[] agent list를 조회합니다
   * 계약 generated path: `aiAgent.bootstrap`
   * 검색용 generated 경로: `bootstrap`
   * 접근 예시: `riido.aiAgent.bootstrap`
   * cache tag: `aiAgent.bootstrap`
   */
  readonly bootstrap: GetAIAgentClientBootstrapEndpoint;
  /**
   * device와 runtime 상태를 다루는 namespace입니다.
   */
  readonly devices: RiidoAIAgentDevicesNamespace;
  /**
   * client가 SSE로 수신하는 상태 변경 stream namespace입니다.
   */
  readonly events: RiidoAIAgentEventsNamespace;
  /**
   * AI Agent 온보딩에서 필요한 서버 제공 초기값을 다루는 namespace입니다. 템플릿 엔티티를 만들거나 관리하지 않습니다.
   */
  readonly onboarding: RiidoAIAgentOnboardingNamespace;
  /**
   * aiAgent.profileThumbnails namespace입니다.
   */
  readonly profileThumbnails: RiidoAIAgentProfileThumbnailsNamespace;
  /**
   * 실행별 읽기 자료의 현재 viewer 권한 필터링 이력입니다.
   */
  readonly runs: RiidoAIAgentRunsNamespace;
  /**
   * task thread에서 AI Agent assignment, thread message, compatibility comment action을 다루는 namespace입니다.
   */
  readonly tasks: RiidoAIAgentTasksNamespace;
}

/**
 * workspace-scoped agent 권한을 통해 daemon 상세와 제어 command를 다루는 v2 namespace입니다.
 */
export interface RiidoV2AIAgentAgentsDaemonNamespace {
  /**
   * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 상세를 조회합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.agents.daemon.details`
   * 검색용 generated 경로: `aiAgent.agents.daemon.details`
   * 접근 예시: `riido.v2.aiAgent.agents.daemon.details`
   * cache tag: `v2.aiAgent.agents.daemon`
   */
  readonly details: GetAIAgentDaemonV2Endpoint;
  /**
   * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 재시작을 요청합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.agents.daemon.restart`
   * 검색용 generated 경로: `aiAgent.agents.daemon.restart`
   * 접근 예시: `riido.v2.aiAgent.agents.daemon.restart`
   * invalidates: `v2.aiAgent.agents.daemon`, `v2.aiAgent.devices.runtimes`
   */
  readonly restart: RestartAIAgentDaemonV2Endpoint;
  /**
   * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 시작을 요청합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.agents.daemon.start`
   * 검색용 generated 경로: `aiAgent.agents.daemon.start`
   * 접근 예시: `riido.v2.aiAgent.agents.daemon.start`
   * invalidates: `v2.aiAgent.agents.daemon`, `v2.aiAgent.devices.runtimes`
   */
  readonly start: StartAIAgentDaemonV2Endpoint;
  /**
   * runtime 설정 화면에서 agent 권한으로 접근 가능한 daemon 중지를 요청합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.agents.daemon.stop`
   * 검색용 generated 경로: `aiAgent.agents.daemon.stop`
   * 접근 예시: `riido.v2.aiAgent.agents.daemon.stop`
   * invalidates: `v2.aiAgent.agents.daemon`, `v2.aiAgent.devices.runtimes`
   */
  readonly stop: StopAIAgentDaemonV2Endpoint;
}

/**
 * workspace 안에 생성되는 agent 설정과 mutation을 다루는 v2 namespace입니다.
 */
export interface RiidoV2AIAgentAgentsNamespace {
  /**
   * Figma agent 추가 화면에서 AI agent 설정을 생성합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.agents.create`
   * 검색용 generated 경로: `aiAgent.agents.create`
   * 접근 예시: `riido.v2.aiAgent.agents.create`
   * invalidates: `v2.aiAgent.bootstrap`, `v2.aiAgent.devices.runtimes`, `v2.aiAgent.tasks.assignableAgents`
   */
  readonly create: CreateAIAgentV2Endpoint;
  /**
   * workspace-scoped agent 권한을 통해 daemon 상세와 제어 command를 다루는 v2 namespace입니다.
   */
  readonly daemon: RiidoV2AIAgentAgentsDaemonNamespace;
  /**
   * 에이전트 현재 작업·큐·실행 기록·활동을 조회합니다.
   * 계약 generated path: `v2.aiAgent.agents.dashboard`
   * 검색용 generated 경로: `aiAgent.agents.dashboard`
   * 접근 예시: `riido.v2.aiAgent.agents.dashboard`
   * cache tag: `v2.agents.dashboard`
   */
  readonly dashboard: GetAgentDashboardV2Endpoint;
  /**
   * agent를 삭제하고 queued/running assignment를 강제로 정리합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.agents.delete`
   * 검색용 generated 경로: `aiAgent.agents.delete`
   * 접근 예시: `riido.v2.aiAgent.agents.delete`
   * invalidates: `v2.aiAgent.bootstrap`, `v2.aiAgent.devices.runtimes`, `v2.aiAgent.agents.editability`, `v2.aiAgent.tasks.assignableAgents`, `v2.aiAgent.tasks.threads`, `v2.aiAgent.tasks.assignedAgentProfiles`
   */
  readonly delete: DeleteAIAgentV2Endpoint;
  /**
   * client control 활성화 전에 agent 수정 가능 여부를 조회합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.agents.editability`
   * 검색용 generated 경로: `aiAgent.agents.editability`
   * 접근 예시: `riido.v2.aiAgent.agents.editability`
   * cache tag: `v2.aiAgent.agents.editability`
   */
  readonly editability: GetAIAgentEditabilityV2Endpoint;
  /**
   * 할당된 task가 없을 때 agent 표시/설정 필드를 수정합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.agents.updateConfiguration`
   * 검색용 generated 경로: `aiAgent.agents.updateConfiguration`
   * 접근 예시: `riido.v2.aiAgent.agents.updateConfiguration`
   * invalidates: `v2.aiAgent.bootstrap`, `v2.aiAgent.agents.editability`, `v2.aiAgent.tasks.assignableAgents`
   */
  readonly updateConfiguration: UpdateAIAgentConfigurationV2Endpoint;
}

/**
 * v2.aiAgent.devices.daemon namespace입니다.
 */
export interface RiidoV2AIAgentDevicesDaemonNamespace {
  /**
   * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 상세를 조회합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.devices.daemon.details`
   * 검색용 generated 경로: `aiAgent.devices.daemon.details`
   * 접근 예시: `riido.v2.aiAgent.devices.daemon.details`
   * cache tag: `v2.aiAgent.devices.daemon`
   */
  readonly details: GetAIAgentDeviceDaemonV2Endpoint;
  /**
   * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 재시작을 요청합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.devices.daemon.restart`
   * 검색용 generated 경로: `aiAgent.devices.daemon.restart`
   * 접근 예시: `riido.v2.aiAgent.devices.daemon.restart`
   * invalidates: `v2.aiAgent.devices.daemon`, `v2.aiAgent.devices.runtimes`
   */
  readonly restart: RestartAIAgentDeviceDaemonV2Endpoint;
  /**
   * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 시작을 요청합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.devices.daemon.start`
   * 검색용 generated 경로: `aiAgent.devices.daemon.start`
   * 접근 예시: `riido.v2.aiAgent.devices.daemon.start`
   * invalidates: `v2.aiAgent.devices.daemon`, `v2.aiAgent.devices.runtimes`
   */
  readonly start: StartAIAgentDeviceDaemonV2Endpoint;
  /**
   * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 중지를 요청합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.devices.daemon.stop`
   * 검색용 generated 경로: `aiAgent.devices.daemon.stop`
   * 접근 예시: `riido.v2.aiAgent.devices.daemon.stop`
   * invalidates: `v2.aiAgent.devices.daemon`, `v2.aiAgent.devices.runtimes`
   */
  readonly stop: StopAIAgentDeviceDaemonV2Endpoint;
}

/**
 * v2.aiAgent.devices.daemons namespace입니다.
 */
export interface RiidoV2AIAgentDevicesDaemonsNamespace {
  /**
   * runtime 설정 화면의 내 기기 영역에서 device_id 기준 daemon 목록을 조회합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.devices.daemons.list`
   * 검색용 generated 경로: `aiAgent.devices.daemons.list`
   * 접근 예시: `riido.v2.aiAgent.devices.daemons.list`
   * cache tag: `v2.aiAgent.devices.daemons`
   */
  readonly list: ListAIAgentDeviceDaemonsV2Endpoint;
}

/**
 * account-owned device/runtime을 선택된 workspace agent 권한에 맞춰 읽는 v2 namespace입니다.
 */
export interface RiidoV2AIAgentDevicesNamespace {
  /**
   * v2.aiAgent.devices.daemon namespace입니다.
   */
  readonly daemon: RiidoV2AIAgentDevicesDaemonNamespace;
  /**
   * v2.aiAgent.devices.daemons namespace입니다.
   */
  readonly daemons: RiidoV2AIAgentDevicesDaemonsNamespace;
  /**
   * 권한이 확인된 principal의 device runtime 상태를 조회합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.devices.runtimes`
   * 검색용 generated 경로: `aiAgent.devices.runtimes`
   * 접근 예시: `riido.v2.aiAgent.devices.runtimes`
   * cache tag: `v2.aiAgent.devices.runtimes`
   */
  readonly runtimes: ListAIAgentDeviceRuntimesV2Endpoint;
}

/**
 * 선택된 workspace 범위로 client가 수신하는 SSE stream namespace입니다.
 */
export interface RiidoV2AIAgentEventsNamespace {
  /**
   * editability, work status, runtime snapshot, task-thread progress에 대한 AI Agent client update를 스트리밍합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.events.stream`
   * 검색용 generated 경로: `aiAgent.events.stream`
   * 접근 예시: `riido.v2.aiAgent.events.stream`
   * cache tag: `v2.aiAgent.events.stream`
   */
  readonly stream: StreamAIAgentClientEventsV2Endpoint;
}

/**
 * 서버 제공 fixture 목록과 fixture 기반 agent 생성 진입점입니다. 템플릿 엔티티를 만들거나 관리하지 않습니다.
 */
export interface RiidoV2AIAgentOnboardingFixturesNamespace extends ListAIAgentOnboardingFixturesV2Endpoint {
  /**
   * 선택한 onboarding fixture를 기준으로 일반 AI agent를 생성합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.onboarding.fixtures.createAgent`
   * 검색용 generated 경로: `aiAgent.onboarding.fixtures.createAgent`
   * 접근 예시: `riido.v2.aiAgent.onboarding.fixtures.createAgent`
   * invalidates: `v2.aiAgent.bootstrap`, `v2.aiAgent.devices.runtimes`, `v2.aiAgent.tasks.assignableAgents`
   */
  readonly createAgent: CreateAIAgentFromOnboardingFixtureV2Endpoint;
}

/**
 * 선택된 workspace에서 빠른 agent 생성을 돕는 onboarding fixture namespace입니다.
 */
export interface RiidoV2AIAgentOnboardingNamespace {
  /**
   * 서버 제공 fixture 목록과 fixture 기반 agent 생성 진입점입니다. 템플릿 엔티티를 만들거나 관리하지 않습니다.
   */
  readonly fixtures: RiidoV2AIAgentOnboardingFixturesNamespace;
}

/**
 * v2.aiAgent.profileThumbnails.uploads namespace입니다.
 */
export interface RiidoV2AIAgentProfileThumbnailsUploadsNamespace {
  /**
   * AI agent 프로필 썸네일 업로드 intent를 발급합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.profileThumbnails.uploads.create`
   * 검색용 generated 경로: `aiAgent.profileThumbnails.uploads.create`
   * 접근 예시: `riido.v2.aiAgent.profileThumbnails.uploads.create`
   */
  readonly create: CreateAIAgentProfileThumbnailUploadV2Endpoint;
}

/**
 * v2.aiAgent.profileThumbnails namespace입니다.
 */
export interface RiidoV2AIAgentProfileThumbnailsNamespace {
  /**
   * v2.aiAgent.profileThumbnails.uploads namespace입니다.
   */
  readonly uploads: RiidoV2AIAgentProfileThumbnailsUploadsNamespace;
}

/**
 * 실행별 읽기 자료의 현재 viewer 권한 필터링 이력입니다.
 */
export interface RiidoV2AIAgentRunsNamespace {
  /**
   * 실행에서 읽은 자료 기록을 현재 viewer 권한으로 조회합니다.
   * 계약 generated path: `v2.aiAgent.runs.reads`
   * 검색용 generated 경로: `aiAgent.runs.reads`
   * 접근 예시: `riido.v2.aiAgent.runs.reads`
   * cache tag: `v2.runs.reads`
   */
  readonly reads: ListAIAgentRunReadsV2Endpoint;
}

/**
 * 선택된 workspace의 task에 여러 AI Agent를 병렬로 배정/해제/중지하는 additive assignment namespace입니다. v1/v2 tasks.assignment 호환 경로는 기존 단일 active 시연 흐름을 유지합니다.
 */
export interface RiidoV2AIAgentTasksAgentAssignmentsNamespace {
  /**
   * task에 AI agent를 additive 방식으로 배정합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.tasks.agentAssignments.create`
   * 검색용 generated 경로: `aiAgent.tasks.agentAssignments.create`
   * 접근 예시: `riido.v2.aiAgent.tasks.agentAssignments.create`
   * invalidates: `v2.aiAgent.bootstrap`, `v2.aiAgent.tasks.assignableAgents`, `v2.aiAgent.tasks.threads`, `v2.aiAgent.tasks.assignedAgentProfiles`, `v2.aiAgent.tasks.threadStreamSubscription`
   */
  readonly create: CreateAIAgentTaskAgentAssignmentV2Endpoint;
  /**
   * task의 특정 AI Agent 참여자를 제거하고 해당 Agent의 관측 active 실행을 모두 중단합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.tasks.agentAssignments.delete`
   * 검색용 generated 경로: `aiAgent.tasks.agentAssignments.delete`
   * 접근 예시: `riido.v2.aiAgent.tasks.agentAssignments.delete`
   * invalidates: `v2.aiAgent.bootstrap`, `v2.aiAgent.tasks.assignableAgents`, `v2.aiAgent.tasks.threads`, `v2.aiAgent.tasks.assignedAgentProfiles`, `v2.aiAgent.tasks.threadStreamSubscription`
   */
  readonly delete: DeleteAIAgentTaskAgentAssignmentV2Endpoint;
  /**
   * task의 특정 AI agent 작업을 agent_id 기준으로 중단합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.tasks.agentAssignments.stop`
   * 검색용 generated 경로: `aiAgent.tasks.agentAssignments.stop`
   * 접근 예시: `riido.v2.aiAgent.tasks.agentAssignments.stop`
   * invalidates: `v2.aiAgent.bootstrap`, `v2.aiAgent.tasks.assignableAgents`, `v2.aiAgent.tasks.threads`, `v2.aiAgent.tasks.assignedAgentProfiles`, `v2.aiAgent.tasks.threadStreamSubscription`
   */
  readonly stop: StopAIAgentTaskAgentAssignmentV2Endpoint;
}

/**
 * v2.aiAgent.tasks.onboardingCompletion namespace입니다.
 */
export interface RiidoV2AIAgentTasksOnboardingCompletionNamespace {
  /**
   * 온보딩 첫 작업 완료 결과를 task에 기록합니다. 실행 배정을 만들지 않습니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.tasks.onboardingCompletion.create`
   * 검색용 generated 경로: `aiAgent.tasks.onboardingCompletion.create`
   * 접근 예시: `riido.v2.aiAgent.tasks.onboardingCompletion.create`
   * invalidates: `v2.aiAgent.bootstrap`, `v2.aiAgent.tasks.assignableAgents`, `v2.aiAgent.tasks.threads`, `v2.aiAgent.tasks.assignedAgentProfiles`, `v2.aiAgent.tasks.threadStreamSubscription`, `v3.aiAgent.tasks.threads`
   */
  readonly create: CompleteAIAgentOnboardingTaskV2Endpoint;
}

/**
 * v2.aiAgent.tasks.threadMessages.reactions namespace입니다.
 */
export interface RiidoV2AIAgentTasksThreadMessagesReactionsNamespace {
  /**
   * task thread message에 사람 멤버의 emoji reaction을 남깁니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.tasks.threadMessages.reactions.add`
   * 검색용 generated 경로: `aiAgent.tasks.threadMessages.reactions.add`
   * 접근 예시: `riido.v2.aiAgent.tasks.threadMessages.reactions.add`
   * invalidates: `v3.aiAgent.tasks.threads`
   */
  readonly add: AddAIAgentTaskThreadMessageReactionV2Endpoint;
  /**
   * task thread message에서 사람 멤버 자신의 emoji reaction을 지웁니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.tasks.threadMessages.reactions.delete`
   * 검색용 generated 경로: `aiAgent.tasks.threadMessages.reactions.delete`
   * 접근 예시: `riido.v2.aiAgent.tasks.threadMessages.reactions.delete`
   * invalidates: `v3.aiAgent.tasks.threads`
   */
  readonly delete: DeleteAIAgentTaskThreadMessageReactionV2Endpoint;
}

/**
 * 선택된 workspace의 task thread에 사용자가 다음 작업 지시를 남기는 정식 message command namespace입니다.
 */
export interface RiidoV2AIAgentTasksThreadMessagesNamespace {
  /**
   * task thread message로 AI agent에게 다음 작업 지시를 전달합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.tasks.threadMessages.create`
   * 검색용 generated 경로: `aiAgent.tasks.threadMessages.create`
   * 접근 예시: `riido.v2.aiAgent.tasks.threadMessages.create`
   * invalidates: `v2.aiAgent.bootstrap`, `v2.aiAgent.tasks.assignableAgents`, `v2.aiAgent.tasks.threads`, `v2.aiAgent.tasks.assignedAgentProfiles`
   */
  readonly create: CreateAIAgentTaskThreadMessageV2Endpoint;
  /**
   * v2.aiAgent.tasks.threadMessages.reactions namespace입니다.
   */
  readonly reactions: RiidoV2AIAgentTasksThreadMessagesReactionsNamespace;
}

/**
 * 선택된 workspace의 task thread에서 AI Agent assignment, thread message, compatibility comment action을 다루는 namespace입니다.
 */
export interface RiidoV2AIAgentTasksNamespace {
  /**
   * 선택된 workspace의 task에 여러 AI Agent를 병렬로 배정/해제/중지하는 additive assignment namespace입니다. v1/v2 tasks.assignment 호환 경로는 기존 단일 active 시연 흐름을 유지합니다.
   */
  readonly agentAssignments: RiidoV2AIAgentTasksAgentAssignmentsNamespace;
  /**
   * task participant dropdown에서 AI agent를 배정합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.tasks.assign`
   * 검색용 generated 경로: `aiAgent.tasks.assign`
   * 접근 예시: `riido.v2.aiAgent.tasks.assign`
   * invalidates: `v2.aiAgent.bootstrap`, `v2.aiAgent.tasks.assignableAgents`, `v2.aiAgent.tasks.threads`, `v2.aiAgent.tasks.assignedAgentProfiles`
   */
  readonly assign: AssignAIAgentTaskV2Endpoint;
  /**
   * task participant dropdown에서 할당 가능한 agent 목록을 조회합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.tasks.assignableAgents`
   * 검색용 generated 경로: `aiAgent.tasks.assignableAgents`
   * 접근 예시: `riido.v2.aiAgent.tasks.assignableAgents`
   * cache tag: `v2.aiAgent.tasks.assignableAgents`
   */
  readonly assignableAgents: ListAIAgentTaskAssignableAgentsV2Endpoint;
  /**
   * workspace task/card에서 기존 active profile 힌트와 지속 Agent 참여자를 별도 맵으로 조회합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.tasks.assignedAgentProfiles`
   * 검색용 generated 경로: `aiAgent.tasks.assignedAgentProfiles`
   * 접근 예시: `riido.v2.aiAgent.tasks.assignedAgentProfiles`
   * cache tag: `v2.aiAgent.tasks.assignedAgentProfiles`
   */
  readonly assignedAgentProfiles: ListWorkspaceAssignedAgentProfilesV2Endpoint;
  /**
   * v2.aiAgent.tasks.onboardingCompletion namespace입니다.
   */
  readonly onboardingCompletion: RiidoV2AIAgentTasksOnboardingCompletionNamespace;
  /**
   * task thread의 stop action으로 AI agent 작업을 중단합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.tasks.stop`
   * 검색용 generated 경로: `aiAgent.tasks.stop`
   * 접근 예시: `riido.v2.aiAgent.tasks.stop`
   * invalidates: `v2.aiAgent.bootstrap`, `v2.aiAgent.tasks.assignableAgents`, `v2.aiAgent.tasks.threads`, `v2.aiAgent.tasks.assignedAgentProfiles`
   */
  readonly stop: StopAIAgentTaskV2Endpoint;
  /**
   * 호환 task comment route로 AI agent에게 메시지를 전달합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.tasks.submitComment`
   * 검색용 generated 경로: `aiAgent.tasks.submitComment`
   * 접근 예시: `riido.v2.aiAgent.tasks.submitComment`
   * invalidates: `v2.aiAgent.bootstrap`, `v2.aiAgent.tasks.assignableAgents`, `v2.aiAgent.tasks.threads`, `v2.aiAgent.tasks.assignedAgentProfiles`
   */
  readonly submitComment: SubmitAIAgentTaskCommentV2Endpoint;
  /**
   * 선택된 workspace의 task thread에 사용자가 다음 작업 지시를 남기는 정식 message command namespace입니다.
   */
  readonly threadMessages: RiidoV2AIAgentTasksThreadMessagesNamespace;
  /**
   * task의 여러 active AI Agent thread를 하나의 SSE stream으로 구독하기 위한 filter handoff를 조회합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.tasks.threadStreamSubscription`
   * 검색용 generated 경로: `aiAgent.tasks.threadStreamSubscription`
   * 접근 예시: `riido.v2.aiAgent.tasks.threadStreamSubscription`
   * cache tag: `v2.aiAgent.tasks.threadStreamSubscription`
   */
  readonly threadStreamSubscription: GetAIAgentTaskThreadStreamSubscriptionV2Endpoint;
  /**
   * active stream link가 있을 때만 이어서 연결할 수 있도록 AI Agent task thread 목록을 조회합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.tasks.threads`
   * 검색용 generated 경로: `aiAgent.tasks.threads`
   * 접근 예시: `riido.v2.aiAgent.tasks.threads`
   * cache tag: `v2.aiAgent.tasks.threads`
   */
  readonly threads: ListAIAgentTaskThreadsV2Endpoint;
  /**
   * task participant에서 AI agent를 제거하고 작업을 중단합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.tasks.unassign`
   * 검색용 generated 경로: `aiAgent.tasks.unassign`
   * 접근 예시: `riido.v2.aiAgent.tasks.unassign`
   * invalidates: `v2.aiAgent.bootstrap`, `v2.aiAgent.tasks.assignableAgents`, `v2.aiAgent.tasks.threads`, `v2.aiAgent.tasks.assignedAgentProfiles`
   */
  readonly unassign: UnassignAIAgentTaskV2Endpoint;
}

/**
 * workspace_id path parameter로 범위가 정해지는 AI Agent v2 namespace입니다.
 */
export interface RiidoV2AIAgentNamespace {
  /**
   * workspace 안에 생성되는 agent 설정과 mutation을 다루는 v2 namespace입니다.
   */
  readonly agents: RiidoV2AIAgentAgentsNamespace;
  /**
   * web 또는 desktop webview client의 AI Agent 설정/온보딩 초기 데이터와 v2.aiAgent.bootstrap.agents[] agent list를 조회합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.bootstrap`
   * 검색용 generated 경로: `aiAgent.bootstrap`
   * 접근 예시: `riido.v2.aiAgent.bootstrap`
   * cache tag: `v2.aiAgent.bootstrap`
   */
  readonly bootstrap: GetAIAgentClientBootstrapV2Endpoint;
  /**
   * 같은 계정의 데스크톱 앱 마지막 접속 시각을 조회합니다 (v2 workspace-scoped)
   * 계약 generated path: `v2.aiAgent.desktopPresence`
   * 검색용 generated 경로: `aiAgent.desktopPresence`
   * 접근 예시: `riido.v2.aiAgent.desktopPresence`
   * cache tag: `v2.aiAgent.desktopPresence`
   */
  readonly desktopPresence: GetAIAgentDesktopPresenceV2Endpoint;
  /**
   * account-owned device/runtime을 선택된 workspace agent 권한에 맞춰 읽는 v2 namespace입니다.
   */
  readonly devices: RiidoV2AIAgentDevicesNamespace;
  /**
   * 선택된 workspace 범위로 client가 수신하는 SSE stream namespace입니다.
   */
  readonly events: RiidoV2AIAgentEventsNamespace;
  /**
   * 선택된 workspace에서 빠른 agent 생성을 돕는 onboarding fixture namespace입니다.
   */
  readonly onboarding: RiidoV2AIAgentOnboardingNamespace;
  /**
   * v2.aiAgent.profileThumbnails namespace입니다.
   */
  readonly profileThumbnails: RiidoV2AIAgentProfileThumbnailsNamespace;
  /**
   * 실행별 읽기 자료의 현재 viewer 권한 필터링 이력입니다.
   */
  readonly runs: RiidoV2AIAgentRunsNamespace;
  /**
   * 선택된 workspace의 task thread에서 AI Agent assignment, thread message, compatibility comment action을 다루는 namespace입니다.
   */
  readonly tasks: RiidoV2AIAgentTasksNamespace;
}

/**
 * v2 client API module입니다. workspace-scoped AI Agent API를 riido.v2.aiAgent.* 경로로 제공합니다. v1은 UI 테스트 호환 표면으로 유지됩니다.
 */
export interface RiidoV2Module {
  /**
   * workspace_id path parameter로 범위가 정해지는 AI Agent v2 namespace입니다.
   */
  readonly aiAgent: RiidoV2AIAgentNamespace;
}

/**
 * 선택된 workspace의 task thread에서 historical AI Agent read model을 다루는 namespace입니다.
 */
export interface RiidoV3AIAgentTasksNamespace {
  /**
   * AI Agent task thread를 user/agent/progress message history로 조회합니다 (v3 workspace-scoped)
   * 계약 generated path: `v3.aiAgent.tasks.threads`
   * 검색용 generated 경로: `aiAgent.tasks.threads`
   * 접근 예시: `riido.v3.aiAgent.tasks.threads`
   * cache tag: `v3.aiAgent.tasks.threads`
   */
  readonly threads: ListAIAgentTaskThreadHistoryV3Endpoint;
}

/**
 * workspace_id path parameter로 범위가 정해지는 AI Agent v3 namespace입니다.
 */
export interface RiidoV3AIAgentNamespace {
  /**
   * 선택된 workspace의 task thread에서 historical AI Agent read model을 다루는 namespace입니다.
   */
  readonly tasks: RiidoV3AIAgentTasksNamespace;
}

/**
 * v3 client API module입니다. workspace-scoped AI Agent API 중 historical thread read model처럼 v2 응답 shape를 바꿀 수 없는 surface를 riido.v3.aiAgent.* 경로로 제공합니다.
 */
export interface RiidoV3Module {
  /**
   * workspace_id path parameter로 범위가 정해지는 AI Agent v3 namespace입니다.
   */
  readonly aiAgent: RiidoV3AIAgentNamespace;
}

/**
 * control-plane API를 DSL client metadata의 module/namespace별로 묶은 config-bound facade입니다.
 */
export interface RiidoControlPlaneClient {
  /**
   * AI Agent client API module입니다. 화면 구성을 소유하지 않고, client가 화면을 구성할 때 필요한 API 의미, 정책, lifecycle, cache 관계를 제공합니다.
   */
  readonly aiAgent: RiidoAIAgentModule;
  /**
   * v2 client API module입니다. workspace-scoped AI Agent API를 riido.v2.aiAgent.* 경로로 제공합니다. v1은 UI 테스트 호환 표면으로 유지됩니다.
   */
  readonly v2: RiidoV2Module;
  /**
   * v3 client API module입니다. workspace-scoped AI Agent API 중 historical thread read model처럼 v2 응답 shape를 바꿀 수 없는 surface를 riido.v3.aiAgent.* 경로로 제공합니다.
   */
  readonly v3: RiidoV3Module;
}

/**
 * control-plane API를 DSL client metadata의 module/namespace별로 묶은 config-bound facade입니다.
 * React QueryClient를 대체하지 않고 request, query/queryOptions, mutation/mutationOptions와 명시적 cache helper만 제공합니다.
 */
export function createRiidoControlPlaneClient(config: RiidoClientConfig): RiidoControlPlaneClient {
  return {
    aiAgent: {
      agents: {
        create: {
          request: (body: CreateAgentConfigurationRequest, options?: RiidoRequestOptions) => createAIAgent(config, body, options),
          mutationKey: createAIAgentMutationKey,
          mutation: (options: RiidoMutationOptions<AgentClientRecordResponse, CreateAIAgentMutationVariables> = {}) => createAIAgentMutationOptions(config, options),
          mutationOptions: (options: RiidoMutationOptions<AgentClientRecordResponse, CreateAIAgentMutationVariables> = {}) => createAIAgentMutationOptions(config, options),
          invalidates: {
            bootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapQueryKeyRoot() }),
            devicesRuntimes: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesQueryKeyRoot() }),
            tasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsQueryKeyRoot() }),
            all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsQueryKeyRoot() })]),
          },
        },
        daemon: {
          details: {
            request: (params: GetAIAgentDaemonPathParams, options?: RiidoRequestOptions) => getAIAgentDaemon(config, params, options),
            queryKeyRoot: getAIAgentDaemonQueryKeyRoot,
            queryKey: getAIAgentDaemonQueryKey,
            query: (params: GetAIAgentDaemonPathParams, options: RiidoQueryOptions<DeviceDaemonDetailResponse> = {}) => getAIAgentDaemonQueryOptions(config, params, options),
            queryOptions: (params: GetAIAgentDaemonPathParams, options: RiidoQueryOptions<DeviceDaemonDetailResponse> = {}) => getAIAgentDaemonQueryOptions(config, params, options),
            invalidate: (queryClient: QueryClient, params: GetAIAgentDaemonPathParams) => queryClient.invalidateQueries({ queryKey: getAIAgentDaemonQueryKey(params) }),
            invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentDaemonQueryKeyRoot() }),
            prefetch: (queryClient: QueryClient, params: GetAIAgentDaemonPathParams, options?: RiidoQueryOptions<DeviceDaemonDetailResponse>) => queryClient.prefetchQuery(getAIAgentDaemonQueryOptions(config, params, options)),
          },
          restart: {
            request: (params: RestartAIAgentDaemonPathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => restartAIAgentDaemon(config, params, body, options),
            mutationKey: restartAIAgentDaemonMutationKey,
            mutation: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, RestartAIAgentDaemonMutationVariables> = {}) => restartAIAgentDaemonMutationOptions(config, options),
            mutationOptions: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, RestartAIAgentDaemonMutationVariables> = {}) => restartAIAgentDaemonMutationOptions(config, options),
            invalidates: {
              agentsDaemon: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentDaemonQueryKeyRoot() }),
              devicesRuntimes: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesQueryKeyRoot() }),
              all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentDaemonQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesQueryKeyRoot() })]),
            },
          },
          start: {
            request: (params: StartAIAgentDaemonPathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => startAIAgentDaemon(config, params, body, options),
            mutationKey: startAIAgentDaemonMutationKey,
            mutation: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, StartAIAgentDaemonMutationVariables> = {}) => startAIAgentDaemonMutationOptions(config, options),
            mutationOptions: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, StartAIAgentDaemonMutationVariables> = {}) => startAIAgentDaemonMutationOptions(config, options),
            invalidates: {
              agentsDaemon: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentDaemonQueryKeyRoot() }),
              devicesRuntimes: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesQueryKeyRoot() }),
              all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentDaemonQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesQueryKeyRoot() })]),
            },
          },
          stop: {
            request: (params: StopAIAgentDaemonPathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => stopAIAgentDaemon(config, params, body, options),
            mutationKey: stopAIAgentDaemonMutationKey,
            mutation: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, StopAIAgentDaemonMutationVariables> = {}) => stopAIAgentDaemonMutationOptions(config, options),
            mutationOptions: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, StopAIAgentDaemonMutationVariables> = {}) => stopAIAgentDaemonMutationOptions(config, options),
            invalidates: {
              agentsDaemon: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentDaemonQueryKeyRoot() }),
              devicesRuntimes: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesQueryKeyRoot() }),
              all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentDaemonQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesQueryKeyRoot() })]),
            },
          },
        },
        dashboard: {
          request: (params: GetAgentDashboardPathParams, options?: RiidoRequestOptions) => getAgentDashboard(config, params, options),
          queryKeyRoot: getAgentDashboardQueryKeyRoot,
          queryKey: getAgentDashboardQueryKey,
          query: (params: GetAgentDashboardPathParams, options: RiidoQueryOptions<AgentDashboardResponse> = {}) => getAgentDashboardQueryOptions(config, params, options),
          queryOptions: (params: GetAgentDashboardPathParams, options: RiidoQueryOptions<AgentDashboardResponse> = {}) => getAgentDashboardQueryOptions(config, params, options),
          invalidate: (queryClient: QueryClient, params: GetAgentDashboardPathParams) => queryClient.invalidateQueries({ queryKey: getAgentDashboardQueryKey(params) }),
          invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAgentDashboardQueryKeyRoot() }),
          prefetch: (queryClient: QueryClient, params: GetAgentDashboardPathParams, options?: RiidoQueryOptions<AgentDashboardResponse>) => queryClient.prefetchQuery(getAgentDashboardQueryOptions(config, params, options)),
        },
        delete: {
          request: (params: DeleteAIAgentPathParams, options?: RiidoRequestOptions) => deleteAIAgent(config, params, options),
          mutationKey: deleteAIAgentMutationKey,
          mutation: (options: RiidoMutationOptions<DeleteAgentResponse, DeleteAIAgentMutationVariables> = {}) => deleteAIAgentMutationOptions(config, options),
          mutationOptions: (options: RiidoMutationOptions<DeleteAgentResponse, DeleteAIAgentMutationVariables> = {}) => deleteAIAgentMutationOptions(config, options),
          invalidates: {
            bootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapQueryKeyRoot() }),
            devicesRuntimes: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesQueryKeyRoot() }),
            agentsEditability: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentEditabilityQueryKeyRoot() }),
            tasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsQueryKeyRoot() }),
            tasksThreads: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsQueryKeyRoot() }),
            all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: getAIAgentEditabilityQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsQueryKeyRoot() })]),
          },
        },
        editability: {
          request: (params: GetAIAgentEditabilityPathParams, options?: RiidoRequestOptions) => getAIAgentEditability(config, params, options),
          queryKeyRoot: getAIAgentEditabilityQueryKeyRoot,
          queryKey: getAIAgentEditabilityQueryKey,
          query: (params: GetAIAgentEditabilityPathParams, options: RiidoQueryOptions<AgentEditabilityResponse> = {}) => getAIAgentEditabilityQueryOptions(config, params, options),
          queryOptions: (params: GetAIAgentEditabilityPathParams, options: RiidoQueryOptions<AgentEditabilityResponse> = {}) => getAIAgentEditabilityQueryOptions(config, params, options),
          invalidate: (queryClient: QueryClient, params: GetAIAgentEditabilityPathParams) => queryClient.invalidateQueries({ queryKey: getAIAgentEditabilityQueryKey(params) }),
          invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentEditabilityQueryKeyRoot() }),
          prefetch: (queryClient: QueryClient, params: GetAIAgentEditabilityPathParams, options?: RiidoQueryOptions<AgentEditabilityResponse>) => queryClient.prefetchQuery(getAIAgentEditabilityQueryOptions(config, params, options)),
        },
        updateConfiguration: {
          request: (params: UpdateAIAgentConfigurationPathParams, body: UpdateAgentConfigurationRequest, options?: RiidoRequestOptions) => updateAIAgentConfiguration(config, params, body, options),
          mutationKey: updateAIAgentConfigurationMutationKey,
          mutation: (options: RiidoMutationOptions<AgentClientRecordResponse, UpdateAIAgentConfigurationMutationVariables> = {}) => updateAIAgentConfigurationMutationOptions(config, options),
          mutationOptions: (options: RiidoMutationOptions<AgentClientRecordResponse, UpdateAIAgentConfigurationMutationVariables> = {}) => updateAIAgentConfigurationMutationOptions(config, options),
          invalidates: {
            bootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapQueryKeyRoot() }),
            agentsEditability: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentEditabilityQueryKeyRoot() }),
            tasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsQueryKeyRoot() }),
            all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: getAIAgentEditabilityQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsQueryKeyRoot() })]),
          },
        },
      },
      bootstrap: {
        request: (options?: RiidoRequestOptions) => getAIAgentClientBootstrap(config, options),
        queryKeyRoot: getAIAgentClientBootstrapQueryKeyRoot,
        queryKey: getAIAgentClientBootstrapQueryKey,
        query: (options: RiidoQueryOptions<ClientBootstrapResponse> = {}) => getAIAgentClientBootstrapQueryOptions(config, options),
        queryOptions: (options: RiidoQueryOptions<ClientBootstrapResponse> = {}) => getAIAgentClientBootstrapQueryOptions(config, options),
        invalidate: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapQueryKey() }),
        invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapQueryKeyRoot() }),
        prefetch: (queryClient: QueryClient, options?: RiidoQueryOptions<ClientBootstrapResponse>) => queryClient.prefetchQuery(getAIAgentClientBootstrapQueryOptions(config, options)),
      },
      devices: {
        daemon: {
          details: {
            request: (params: GetAIAgentDeviceDaemonPathParams, options?: RiidoRequestOptions) => getAIAgentDeviceDaemon(config, params, options),
            queryKeyRoot: getAIAgentDeviceDaemonQueryKeyRoot,
            queryKey: getAIAgentDeviceDaemonQueryKey,
            query: (params: GetAIAgentDeviceDaemonPathParams, options: RiidoQueryOptions<DeviceDaemonDetailResponse> = {}) => getAIAgentDeviceDaemonQueryOptions(config, params, options),
            queryOptions: (params: GetAIAgentDeviceDaemonPathParams, options: RiidoQueryOptions<DeviceDaemonDetailResponse> = {}) => getAIAgentDeviceDaemonQueryOptions(config, params, options),
            invalidate: (queryClient: QueryClient, params: GetAIAgentDeviceDaemonPathParams) => queryClient.invalidateQueries({ queryKey: getAIAgentDeviceDaemonQueryKey(params) }),
            invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentDeviceDaemonQueryKeyRoot() }),
            prefetch: (queryClient: QueryClient, params: GetAIAgentDeviceDaemonPathParams, options?: RiidoQueryOptions<DeviceDaemonDetailResponse>) => queryClient.prefetchQuery(getAIAgentDeviceDaemonQueryOptions(config, params, options)),
          },
          restart: {
            request: (params: RestartAIAgentDeviceDaemonPathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => restartAIAgentDeviceDaemon(config, params, body, options),
            mutationKey: restartAIAgentDeviceDaemonMutationKey,
            mutation: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, RestartAIAgentDeviceDaemonMutationVariables> = {}) => restartAIAgentDeviceDaemonMutationOptions(config, options),
            mutationOptions: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, RestartAIAgentDeviceDaemonMutationVariables> = {}) => restartAIAgentDeviceDaemonMutationOptions(config, options),
            invalidates: {
              devicesDaemon: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentDeviceDaemonQueryKeyRoot() }),
              devicesRuntimes: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesQueryKeyRoot() }),
              all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentDeviceDaemonQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesQueryKeyRoot() })]),
            },
          },
          start: {
            request: (params: StartAIAgentDeviceDaemonPathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => startAIAgentDeviceDaemon(config, params, body, options),
            mutationKey: startAIAgentDeviceDaemonMutationKey,
            mutation: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, StartAIAgentDeviceDaemonMutationVariables> = {}) => startAIAgentDeviceDaemonMutationOptions(config, options),
            mutationOptions: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, StartAIAgentDeviceDaemonMutationVariables> = {}) => startAIAgentDeviceDaemonMutationOptions(config, options),
            invalidates: {
              devicesDaemon: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentDeviceDaemonQueryKeyRoot() }),
              devicesRuntimes: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesQueryKeyRoot() }),
              all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentDeviceDaemonQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesQueryKeyRoot() })]),
            },
          },
          stop: {
            request: (params: StopAIAgentDeviceDaemonPathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => stopAIAgentDeviceDaemon(config, params, body, options),
            mutationKey: stopAIAgentDeviceDaemonMutationKey,
            mutation: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, StopAIAgentDeviceDaemonMutationVariables> = {}) => stopAIAgentDeviceDaemonMutationOptions(config, options),
            mutationOptions: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, StopAIAgentDeviceDaemonMutationVariables> = {}) => stopAIAgentDeviceDaemonMutationOptions(config, options),
            invalidates: {
              devicesDaemon: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentDeviceDaemonQueryKeyRoot() }),
              devicesRuntimes: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesQueryKeyRoot() }),
              all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentDeviceDaemonQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesQueryKeyRoot() })]),
            },
          },
        },
        daemons: {
          list: {
            request: (params: ListAIAgentDeviceDaemonsPathParams, options?: RiidoRequestOptions) => listAIAgentDeviceDaemons(config, params, options),
            queryKeyRoot: listAIAgentDeviceDaemonsQueryKeyRoot,
            queryKey: listAIAgentDeviceDaemonsQueryKey,
            query: (params: ListAIAgentDeviceDaemonsPathParams, options: RiidoQueryOptions<DeviceDaemonListResponse> = {}) => listAIAgentDeviceDaemonsQueryOptions(config, params, options),
            queryOptions: (params: ListAIAgentDeviceDaemonsPathParams, options: RiidoQueryOptions<DeviceDaemonListResponse> = {}) => listAIAgentDeviceDaemonsQueryOptions(config, params, options),
            invalidate: (queryClient: QueryClient, params: ListAIAgentDeviceDaemonsPathParams) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceDaemonsQueryKey(params) }),
            invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceDaemonsQueryKeyRoot() }),
            prefetch: (queryClient: QueryClient, params: ListAIAgentDeviceDaemonsPathParams, options?: RiidoQueryOptions<DeviceDaemonListResponse>) => queryClient.prefetchQuery(listAIAgentDeviceDaemonsQueryOptions(config, params, options)),
          },
        },
        runtimes: {
          request: (options?: RiidoRequestOptions) => listAIAgentDeviceRuntimes(config, options),
          queryKeyRoot: listAIAgentDeviceRuntimesQueryKeyRoot,
          queryKey: listAIAgentDeviceRuntimesQueryKey,
          query: (options: RiidoQueryOptions<DeviceRuntimeListResponse> = {}) => listAIAgentDeviceRuntimesQueryOptions(config, options),
          queryOptions: (options: RiidoQueryOptions<DeviceRuntimeListResponse> = {}) => listAIAgentDeviceRuntimesQueryOptions(config, options),
          invalidate: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesQueryKey() }),
          invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesQueryKeyRoot() }),
          prefetch: (queryClient: QueryClient, options?: RiidoQueryOptions<DeviceRuntimeListResponse>) => queryClient.prefetchQuery(listAIAgentDeviceRuntimesQueryOptions(config, options)),
        },
      },
      events: {
        stream: {
          request: (options?: RiidoRequestOptions) => streamAIAgentClientEvents(config, options),
          queryKeyRoot: streamAIAgentClientEventsQueryKeyRoot,
          queryKey: streamAIAgentClientEventsQueryKey,
          query: (options: RiidoQueryOptions<Response> = {}) => streamAIAgentClientEventsQueryOptions(config, options),
          queryOptions: (options: RiidoQueryOptions<Response> = {}) => streamAIAgentClientEventsQueryOptions(config, options),
          invalidate: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: streamAIAgentClientEventsQueryKey() }),
          invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: streamAIAgentClientEventsQueryKeyRoot() }),
          prefetch: (queryClient: QueryClient, options?: RiidoQueryOptions<Response>) => queryClient.prefetchQuery(streamAIAgentClientEventsQueryOptions(config, options)),
        },
      },
      onboarding: {
        fixtures: {
          request: (options?: RiidoRequestOptions) => listAIAgentOnboardingFixtures(config, options),
          queryKeyRoot: listAIAgentOnboardingFixturesQueryKeyRoot,
          queryKey: listAIAgentOnboardingFixturesQueryKey,
          query: (options: RiidoQueryOptions<AgentOnboardingFixtureListResponse> = {}) => listAIAgentOnboardingFixturesQueryOptions(config, options),
          queryOptions: (options: RiidoQueryOptions<AgentOnboardingFixtureListResponse> = {}) => listAIAgentOnboardingFixturesQueryOptions(config, options),
          invalidate: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentOnboardingFixturesQueryKey() }),
          invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentOnboardingFixturesQueryKeyRoot() }),
          prefetch: (queryClient: QueryClient, options?: RiidoQueryOptions<AgentOnboardingFixtureListResponse>) => queryClient.prefetchQuery(listAIAgentOnboardingFixturesQueryOptions(config, options)),
          createAgent: {
            request: (params: CreateAIAgentFromOnboardingFixturePathParams, body: CreateOnboardingAgentRequest, options?: RiidoRequestOptions) => createAIAgentFromOnboardingFixture(config, params, body, options),
            mutationKey: createAIAgentFromOnboardingFixtureMutationKey,
            mutation: (options: RiidoMutationOptions<AgentClientRecordResponse, CreateAIAgentFromOnboardingFixtureMutationVariables> = {}) => createAIAgentFromOnboardingFixtureMutationOptions(config, options),
            mutationOptions: (options: RiidoMutationOptions<AgentClientRecordResponse, CreateAIAgentFromOnboardingFixtureMutationVariables> = {}) => createAIAgentFromOnboardingFixtureMutationOptions(config, options),
            invalidates: {
              bootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapQueryKeyRoot() }),
              devicesRuntimes: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesQueryKeyRoot() }),
              tasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsQueryKeyRoot() }),
              all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsQueryKeyRoot() })]),
            },
          },
        },
      },
      profileThumbnails: {
        uploads: {
          create: {
            request: (body: CreateAgentProfileThumbnailUploadRequest, options?: RiidoRequestOptions) => createAIAgentProfileThumbnailUpload(config, body, options),
            mutationKey: createAIAgentProfileThumbnailUploadMutationKey,
            mutation: (options: RiidoMutationOptions<AgentProfileThumbnailUploadResponse, CreateAIAgentProfileThumbnailUploadMutationVariables> = {}) => createAIAgentProfileThumbnailUploadMutationOptions(config, options),
            mutationOptions: (options: RiidoMutationOptions<AgentProfileThumbnailUploadResponse, CreateAIAgentProfileThumbnailUploadMutationVariables> = {}) => createAIAgentProfileThumbnailUploadMutationOptions(config, options),
            invalidates: {
            },
          },
        },
      },
      runs: {
        reads: {
          request: (params: ListAIAgentRunReadsPathParams, options?: RiidoRequestOptions) => listAIAgentRunReads(config, params, options),
          queryKeyRoot: listAIAgentRunReadsQueryKeyRoot,
          queryKey: listAIAgentRunReadsQueryKey,
          query: (params: ListAIAgentRunReadsPathParams, options: RiidoQueryOptions<AIAgentRunReadsResponse> = {}) => listAIAgentRunReadsQueryOptions(config, params, options),
          queryOptions: (params: ListAIAgentRunReadsPathParams, options: RiidoQueryOptions<AIAgentRunReadsResponse> = {}) => listAIAgentRunReadsQueryOptions(config, params, options),
          invalidate: (queryClient: QueryClient, params: ListAIAgentRunReadsPathParams) => queryClient.invalidateQueries({ queryKey: listAIAgentRunReadsQueryKey(params) }),
          invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentRunReadsQueryKeyRoot() }),
          prefetch: (queryClient: QueryClient, params: ListAIAgentRunReadsPathParams, options?: RiidoQueryOptions<AIAgentRunReadsResponse>) => queryClient.prefetchQuery(listAIAgentRunReadsQueryOptions(config, params, options)),
        },
      },
      tasks: {
        assign: {
          request: (params: AssignAIAgentTaskPathParams, body: AssignAIAgentTaskRequest, options?: RiidoRequestOptions) => assignAIAgentTask(config, params, body, options),
          mutationKey: assignAIAgentTaskMutationKey,
          mutation: (options: RiidoMutationOptions<AIAgentTaskActionResponse, AssignAIAgentTaskMutationVariables> = {}) => assignAIAgentTaskMutationOptions(config, options),
          mutationOptions: (options: RiidoMutationOptions<AIAgentTaskActionResponse, AssignAIAgentTaskMutationVariables> = {}) => assignAIAgentTaskMutationOptions(config, options),
          invalidates: {
            bootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapQueryKeyRoot() }),
            tasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsQueryKeyRoot() }),
            tasksThreads: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsQueryKeyRoot() }),
            all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsQueryKeyRoot() })]),
          },
        },
        assignableAgents: {
          request: (params: ListAIAgentTaskAssignableAgentsPathParams, options?: RiidoRequestOptions) => listAIAgentTaskAssignableAgents(config, params, options),
          queryKeyRoot: listAIAgentTaskAssignableAgentsQueryKeyRoot,
          queryKey: listAIAgentTaskAssignableAgentsQueryKey,
          query: (params: ListAIAgentTaskAssignableAgentsPathParams, options: RiidoQueryOptions<AgentClientListResponse> = {}) => listAIAgentTaskAssignableAgentsQueryOptions(config, params, options),
          queryOptions: (params: ListAIAgentTaskAssignableAgentsPathParams, options: RiidoQueryOptions<AgentClientListResponse> = {}) => listAIAgentTaskAssignableAgentsQueryOptions(config, params, options),
          invalidate: (queryClient: QueryClient, params: ListAIAgentTaskAssignableAgentsPathParams) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsQueryKey(params) }),
          invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsQueryKeyRoot() }),
          prefetch: (queryClient: QueryClient, params: ListAIAgentTaskAssignableAgentsPathParams, options?: RiidoQueryOptions<AgentClientListResponse>) => queryClient.prefetchQuery(listAIAgentTaskAssignableAgentsQueryOptions(config, params, options)),
        },
        stop: {
          request: (params: StopAIAgentTaskPathParams, body: StopAIAgentTaskRequest, options?: RiidoRequestOptions) => stopAIAgentTask(config, params, body, options),
          mutationKey: stopAIAgentTaskMutationKey,
          mutation: (options: RiidoMutationOptions<AIAgentTaskActionResponse, StopAIAgentTaskMutationVariables> = {}) => stopAIAgentTaskMutationOptions(config, options),
          mutationOptions: (options: RiidoMutationOptions<AIAgentTaskActionResponse, StopAIAgentTaskMutationVariables> = {}) => stopAIAgentTaskMutationOptions(config, options),
          invalidates: {
            bootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapQueryKeyRoot() }),
            tasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsQueryKeyRoot() }),
            tasksThreads: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsQueryKeyRoot() }),
            all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsQueryKeyRoot() })]),
          },
        },
        submitComment: {
          request: (params: SubmitAIAgentTaskCommentPathParams, body: SubmitAIAgentTaskCommentRequest, options?: RiidoRequestOptions) => submitAIAgentTaskComment(config, params, body, options),
          mutationKey: submitAIAgentTaskCommentMutationKey,
          mutation: (options: RiidoMutationOptions<AIAgentTaskActionResponse, SubmitAIAgentTaskCommentMutationVariables> = {}) => submitAIAgentTaskCommentMutationOptions(config, options),
          mutationOptions: (options: RiidoMutationOptions<AIAgentTaskActionResponse, SubmitAIAgentTaskCommentMutationVariables> = {}) => submitAIAgentTaskCommentMutationOptions(config, options),
          invalidates: {
            bootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapQueryKeyRoot() }),
            tasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsQueryKeyRoot() }),
            tasksThreads: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsQueryKeyRoot() }),
            all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsQueryKeyRoot() })]),
          },
        },
        threadMessages: {
          create: {
            request: (params: CreateAIAgentTaskThreadMessagePathParams, body: CreateAIAgentTaskThreadMessageRequest, options?: RiidoRequestOptions) => createAIAgentTaskThreadMessage(config, params, body, options),
            mutationKey: createAIAgentTaskThreadMessageMutationKey,
            mutation: (options: RiidoMutationOptions<AIAgentTaskActionResponse, CreateAIAgentTaskThreadMessageMutationVariables> = {}) => createAIAgentTaskThreadMessageMutationOptions(config, options),
            mutationOptions: (options: RiidoMutationOptions<AIAgentTaskActionResponse, CreateAIAgentTaskThreadMessageMutationVariables> = {}) => createAIAgentTaskThreadMessageMutationOptions(config, options),
            invalidates: {
              bootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapQueryKeyRoot() }),
              tasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsQueryKeyRoot() }),
              tasksThreads: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsQueryKeyRoot() }),
              all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsQueryKeyRoot() })]),
            },
          },
        },
        threads: {
          request: (params: ListAIAgentTaskThreadsPathParams, options?: RiidoRequestOptions) => listAIAgentTaskThreads(config, params, options),
          queryKeyRoot: listAIAgentTaskThreadsQueryKeyRoot,
          queryKey: listAIAgentTaskThreadsQueryKey,
          query: (params: ListAIAgentTaskThreadsPathParams, options: RiidoQueryOptions<AIAgentTaskThreadCollectionResponse> = {}) => listAIAgentTaskThreadsQueryOptions(config, params, options),
          queryOptions: (params: ListAIAgentTaskThreadsPathParams, options: RiidoQueryOptions<AIAgentTaskThreadCollectionResponse> = {}) => listAIAgentTaskThreadsQueryOptions(config, params, options),
          invalidate: (queryClient: QueryClient, params: ListAIAgentTaskThreadsPathParams) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsQueryKey(params) }),
          invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsQueryKeyRoot() }),
          prefetch: (queryClient: QueryClient, params: ListAIAgentTaskThreadsPathParams, options?: RiidoQueryOptions<AIAgentTaskThreadCollectionResponse>) => queryClient.prefetchQuery(listAIAgentTaskThreadsQueryOptions(config, params, options)),
        },
        unassign: {
          request: (params: UnassignAIAgentTaskPathParams, body: UnassignAIAgentTaskRequest, options?: RiidoRequestOptions) => unassignAIAgentTask(config, params, body, options),
          mutationKey: unassignAIAgentTaskMutationKey,
          mutation: (options: RiidoMutationOptions<AIAgentTaskActionResponse, UnassignAIAgentTaskMutationVariables> = {}) => unassignAIAgentTaskMutationOptions(config, options),
          mutationOptions: (options: RiidoMutationOptions<AIAgentTaskActionResponse, UnassignAIAgentTaskMutationVariables> = {}) => unassignAIAgentTaskMutationOptions(config, options),
          invalidates: {
            bootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapQueryKeyRoot() }),
            tasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsQueryKeyRoot() }),
            tasksThreads: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsQueryKeyRoot() }),
            all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsQueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsQueryKeyRoot() })]),
          },
        },
      },
    },
    v2: {
      aiAgent: {
        agents: {
          create: {
            request: (params: CreateAIAgentV2PathParams, body: CreateAgentConfigurationRequest, options?: RiidoRequestOptions) => createAIAgentV2(config, params, body, options),
            mutationKey: createAIAgentV2MutationKey,
            mutation: (options: RiidoMutationOptions<AgentClientRecordResponseV2, CreateAIAgentV2MutationVariables> = {}) => createAIAgentV2MutationOptions(config, options),
            mutationOptions: (options: RiidoMutationOptions<AgentClientRecordResponseV2, CreateAIAgentV2MutationVariables> = {}) => createAIAgentV2MutationOptions(config, options),
            invalidates: {
              aiAgentBootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }),
              aiAgentDevicesRuntimes: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesV2QueryKeyRoot() }),
              aiAgentTasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }),
              all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() })]),
            },
          },
          daemon: {
            details: {
              request: (params: GetAIAgentDaemonV2PathParams, options?: RiidoRequestOptions) => getAIAgentDaemonV2(config, params, options),
              queryKeyRoot: getAIAgentDaemonV2QueryKeyRoot,
              queryKey: getAIAgentDaemonV2QueryKey,
              query: (params: GetAIAgentDaemonV2PathParams, options: RiidoQueryOptions<DeviceDaemonDetailResponse> = {}) => getAIAgentDaemonV2QueryOptions(config, params, options),
              queryOptions: (params: GetAIAgentDaemonV2PathParams, options: RiidoQueryOptions<DeviceDaemonDetailResponse> = {}) => getAIAgentDaemonV2QueryOptions(config, params, options),
              invalidate: (queryClient: QueryClient, params: GetAIAgentDaemonV2PathParams) => queryClient.invalidateQueries({ queryKey: getAIAgentDaemonV2QueryKey(params) }),
              invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentDaemonV2QueryKeyRoot() }),
              prefetch: (queryClient: QueryClient, params: GetAIAgentDaemonV2PathParams, options?: RiidoQueryOptions<DeviceDaemonDetailResponse>) => queryClient.prefetchQuery(getAIAgentDaemonV2QueryOptions(config, params, options)),
            },
            restart: {
              request: (params: RestartAIAgentDaemonV2PathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => restartAIAgentDaemonV2(config, params, body, options),
              mutationKey: restartAIAgentDaemonV2MutationKey,
              mutation: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, RestartAIAgentDaemonV2MutationVariables> = {}) => restartAIAgentDaemonV2MutationOptions(config, options),
              mutationOptions: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, RestartAIAgentDaemonV2MutationVariables> = {}) => restartAIAgentDaemonV2MutationOptions(config, options),
              invalidates: {
                aiAgentAgentsDaemon: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentDaemonV2QueryKeyRoot() }),
                aiAgentDevicesRuntimes: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesV2QueryKeyRoot() }),
                all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentDaemonV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesV2QueryKeyRoot() })]),
              },
            },
            start: {
              request: (params: StartAIAgentDaemonV2PathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => startAIAgentDaemonV2(config, params, body, options),
              mutationKey: startAIAgentDaemonV2MutationKey,
              mutation: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, StartAIAgentDaemonV2MutationVariables> = {}) => startAIAgentDaemonV2MutationOptions(config, options),
              mutationOptions: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, StartAIAgentDaemonV2MutationVariables> = {}) => startAIAgentDaemonV2MutationOptions(config, options),
              invalidates: {
                aiAgentAgentsDaemon: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentDaemonV2QueryKeyRoot() }),
                aiAgentDevicesRuntimes: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesV2QueryKeyRoot() }),
                all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentDaemonV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesV2QueryKeyRoot() })]),
              },
            },
            stop: {
              request: (params: StopAIAgentDaemonV2PathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => stopAIAgentDaemonV2(config, params, body, options),
              mutationKey: stopAIAgentDaemonV2MutationKey,
              mutation: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, StopAIAgentDaemonV2MutationVariables> = {}) => stopAIAgentDaemonV2MutationOptions(config, options),
              mutationOptions: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, StopAIAgentDaemonV2MutationVariables> = {}) => stopAIAgentDaemonV2MutationOptions(config, options),
              invalidates: {
                aiAgentAgentsDaemon: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentDaemonV2QueryKeyRoot() }),
                aiAgentDevicesRuntimes: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesV2QueryKeyRoot() }),
                all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentDaemonV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesV2QueryKeyRoot() })]),
              },
            },
          },
          dashboard: {
            request: (params: GetAgentDashboardV2PathParams, options?: RiidoRequestOptions) => getAgentDashboardV2(config, params, options),
            queryKeyRoot: getAgentDashboardV2QueryKeyRoot,
            queryKey: getAgentDashboardV2QueryKey,
            query: (params: GetAgentDashboardV2PathParams, options: RiidoQueryOptions<AgentDashboardResponse> = {}) => getAgentDashboardV2QueryOptions(config, params, options),
            queryOptions: (params: GetAgentDashboardV2PathParams, options: RiidoQueryOptions<AgentDashboardResponse> = {}) => getAgentDashboardV2QueryOptions(config, params, options),
            invalidate: (queryClient: QueryClient, params: GetAgentDashboardV2PathParams) => queryClient.invalidateQueries({ queryKey: getAgentDashboardV2QueryKey(params) }),
            invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAgentDashboardV2QueryKeyRoot() }),
            prefetch: (queryClient: QueryClient, params: GetAgentDashboardV2PathParams, options?: RiidoQueryOptions<AgentDashboardResponse>) => queryClient.prefetchQuery(getAgentDashboardV2QueryOptions(config, params, options)),
          },
          delete: {
            request: (params: DeleteAIAgentV2PathParams, options?: RiidoRequestOptions) => deleteAIAgentV2(config, params, options),
            mutationKey: deleteAIAgentV2MutationKey,
            mutation: (options: RiidoMutationOptions<DeleteAgentResponse, DeleteAIAgentV2MutationVariables> = {}) => deleteAIAgentV2MutationOptions(config, options),
            mutationOptions: (options: RiidoMutationOptions<DeleteAgentResponse, DeleteAIAgentV2MutationVariables> = {}) => deleteAIAgentV2MutationOptions(config, options),
            invalidates: {
              aiAgentBootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }),
              aiAgentDevicesRuntimes: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesV2QueryKeyRoot() }),
              aiAgentAgentsEditability: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentEditabilityV2QueryKeyRoot() }),
              aiAgentTasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }),
              aiAgentTasksThreads: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKeyRoot() }),
              aiAgentTasksAssignedAgentProfiles: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot() }),
              all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: getAIAgentEditabilityV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot() })]),
            },
          },
          editability: {
            request: (params: GetAIAgentEditabilityV2PathParams, options?: RiidoRequestOptions) => getAIAgentEditabilityV2(config, params, options),
            queryKeyRoot: getAIAgentEditabilityV2QueryKeyRoot,
            queryKey: getAIAgentEditabilityV2QueryKey,
            query: (params: GetAIAgentEditabilityV2PathParams, options: RiidoQueryOptions<AgentEditabilityResponse> = {}) => getAIAgentEditabilityV2QueryOptions(config, params, options),
            queryOptions: (params: GetAIAgentEditabilityV2PathParams, options: RiidoQueryOptions<AgentEditabilityResponse> = {}) => getAIAgentEditabilityV2QueryOptions(config, params, options),
            invalidate: (queryClient: QueryClient, params: GetAIAgentEditabilityV2PathParams) => queryClient.invalidateQueries({ queryKey: getAIAgentEditabilityV2QueryKey(params) }),
            invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentEditabilityV2QueryKeyRoot() }),
            prefetch: (queryClient: QueryClient, params: GetAIAgentEditabilityV2PathParams, options?: RiidoQueryOptions<AgentEditabilityResponse>) => queryClient.prefetchQuery(getAIAgentEditabilityV2QueryOptions(config, params, options)),
          },
          updateConfiguration: {
            request: (params: UpdateAIAgentConfigurationV2PathParams, body: UpdateAgentConfigurationRequest, options?: RiidoRequestOptions) => updateAIAgentConfigurationV2(config, params, body, options),
            mutationKey: updateAIAgentConfigurationV2MutationKey,
            mutation: (options: RiidoMutationOptions<AgentClientRecordResponseV2, UpdateAIAgentConfigurationV2MutationVariables> = {}) => updateAIAgentConfigurationV2MutationOptions(config, options),
            mutationOptions: (options: RiidoMutationOptions<AgentClientRecordResponseV2, UpdateAIAgentConfigurationV2MutationVariables> = {}) => updateAIAgentConfigurationV2MutationOptions(config, options),
            invalidates: {
              aiAgentBootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }),
              aiAgentAgentsEditability: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentEditabilityV2QueryKeyRoot() }),
              aiAgentTasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }),
              all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: getAIAgentEditabilityV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() })]),
            },
          },
        },
        bootstrap: {
          request: (params: GetAIAgentClientBootstrapV2PathParams, options?: RiidoRequestOptions) => getAIAgentClientBootstrapV2(config, params, options),
          queryKeyRoot: getAIAgentClientBootstrapV2QueryKeyRoot,
          queryKey: getAIAgentClientBootstrapV2QueryKey,
          query: (params: GetAIAgentClientBootstrapV2PathParams, options: RiidoQueryOptions<ClientBootstrapResponseV2> = {}) => getAIAgentClientBootstrapV2QueryOptions(config, params, options),
          queryOptions: (params: GetAIAgentClientBootstrapV2PathParams, options: RiidoQueryOptions<ClientBootstrapResponseV2> = {}) => getAIAgentClientBootstrapV2QueryOptions(config, params, options),
          invalidate: (queryClient: QueryClient, params: GetAIAgentClientBootstrapV2PathParams) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKey(params) }),
          invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }),
          prefetch: (queryClient: QueryClient, params: GetAIAgentClientBootstrapV2PathParams, options?: RiidoQueryOptions<ClientBootstrapResponseV2>) => queryClient.prefetchQuery(getAIAgentClientBootstrapV2QueryOptions(config, params, options)),
        },
        desktopPresence: {
          request: (params: GetAIAgentDesktopPresenceV2PathParams, options?: RiidoRequestOptions) => getAIAgentDesktopPresenceV2(config, params, options),
          queryKeyRoot: getAIAgentDesktopPresenceV2QueryKeyRoot,
          queryKey: getAIAgentDesktopPresenceV2QueryKey,
          query: (params: GetAIAgentDesktopPresenceV2PathParams, options: RiidoQueryOptions<AIAgentDesktopPresenceResponse> = {}) => getAIAgentDesktopPresenceV2QueryOptions(config, params, options),
          queryOptions: (params: GetAIAgentDesktopPresenceV2PathParams, options: RiidoQueryOptions<AIAgentDesktopPresenceResponse> = {}) => getAIAgentDesktopPresenceV2QueryOptions(config, params, options),
          invalidate: (queryClient: QueryClient, params: GetAIAgentDesktopPresenceV2PathParams) => queryClient.invalidateQueries({ queryKey: getAIAgentDesktopPresenceV2QueryKey(params) }),
          invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentDesktopPresenceV2QueryKeyRoot() }),
          prefetch: (queryClient: QueryClient, params: GetAIAgentDesktopPresenceV2PathParams, options?: RiidoQueryOptions<AIAgentDesktopPresenceResponse>) => queryClient.prefetchQuery(getAIAgentDesktopPresenceV2QueryOptions(config, params, options)),
        },
        devices: {
          daemon: {
            details: {
              request: (params: GetAIAgentDeviceDaemonV2PathParams, options?: RiidoRequestOptions) => getAIAgentDeviceDaemonV2(config, params, options),
              queryKeyRoot: getAIAgentDeviceDaemonV2QueryKeyRoot,
              queryKey: getAIAgentDeviceDaemonV2QueryKey,
              query: (params: GetAIAgentDeviceDaemonV2PathParams, options: RiidoQueryOptions<DeviceDaemonDetailResponse> = {}) => getAIAgentDeviceDaemonV2QueryOptions(config, params, options),
              queryOptions: (params: GetAIAgentDeviceDaemonV2PathParams, options: RiidoQueryOptions<DeviceDaemonDetailResponse> = {}) => getAIAgentDeviceDaemonV2QueryOptions(config, params, options),
              invalidate: (queryClient: QueryClient, params: GetAIAgentDeviceDaemonV2PathParams) => queryClient.invalidateQueries({ queryKey: getAIAgentDeviceDaemonV2QueryKey(params) }),
              invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentDeviceDaemonV2QueryKeyRoot() }),
              prefetch: (queryClient: QueryClient, params: GetAIAgentDeviceDaemonV2PathParams, options?: RiidoQueryOptions<DeviceDaemonDetailResponse>) => queryClient.prefetchQuery(getAIAgentDeviceDaemonV2QueryOptions(config, params, options)),
            },
            restart: {
              request: (params: RestartAIAgentDeviceDaemonV2PathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => restartAIAgentDeviceDaemonV2(config, params, body, options),
              mutationKey: restartAIAgentDeviceDaemonV2MutationKey,
              mutation: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, RestartAIAgentDeviceDaemonV2MutationVariables> = {}) => restartAIAgentDeviceDaemonV2MutationOptions(config, options),
              mutationOptions: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, RestartAIAgentDeviceDaemonV2MutationVariables> = {}) => restartAIAgentDeviceDaemonV2MutationOptions(config, options),
              invalidates: {
                aiAgentDevicesDaemon: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentDeviceDaemonV2QueryKeyRoot() }),
                aiAgentDevicesRuntimes: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesV2QueryKeyRoot() }),
                all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentDeviceDaemonV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesV2QueryKeyRoot() })]),
              },
            },
            start: {
              request: (params: StartAIAgentDeviceDaemonV2PathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => startAIAgentDeviceDaemonV2(config, params, body, options),
              mutationKey: startAIAgentDeviceDaemonV2MutationKey,
              mutation: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, StartAIAgentDeviceDaemonV2MutationVariables> = {}) => startAIAgentDeviceDaemonV2MutationOptions(config, options),
              mutationOptions: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, StartAIAgentDeviceDaemonV2MutationVariables> = {}) => startAIAgentDeviceDaemonV2MutationOptions(config, options),
              invalidates: {
                aiAgentDevicesDaemon: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentDeviceDaemonV2QueryKeyRoot() }),
                aiAgentDevicesRuntimes: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesV2QueryKeyRoot() }),
                all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentDeviceDaemonV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesV2QueryKeyRoot() })]),
              },
            },
            stop: {
              request: (params: StopAIAgentDeviceDaemonV2PathParams, body: ControlDeviceDaemonRequest, options?: RiidoRequestOptions) => stopAIAgentDeviceDaemonV2(config, params, body, options),
              mutationKey: stopAIAgentDeviceDaemonV2MutationKey,
              mutation: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, StopAIAgentDeviceDaemonV2MutationVariables> = {}) => stopAIAgentDeviceDaemonV2MutationOptions(config, options),
              mutationOptions: (options: RiidoMutationOptions<DeviceDaemonCommandResponse, StopAIAgentDeviceDaemonV2MutationVariables> = {}) => stopAIAgentDeviceDaemonV2MutationOptions(config, options),
              invalidates: {
                aiAgentDevicesDaemon: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentDeviceDaemonV2QueryKeyRoot() }),
                aiAgentDevicesRuntimes: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesV2QueryKeyRoot() }),
                all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentDeviceDaemonV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesV2QueryKeyRoot() })]),
              },
            },
          },
          daemons: {
            list: {
              request: (params: ListAIAgentDeviceDaemonsV2PathParams, options?: RiidoRequestOptions) => listAIAgentDeviceDaemonsV2(config, params, options),
              queryKeyRoot: listAIAgentDeviceDaemonsV2QueryKeyRoot,
              queryKey: listAIAgentDeviceDaemonsV2QueryKey,
              query: (params: ListAIAgentDeviceDaemonsV2PathParams, options: RiidoQueryOptions<DeviceDaemonListResponse> = {}) => listAIAgentDeviceDaemonsV2QueryOptions(config, params, options),
              queryOptions: (params: ListAIAgentDeviceDaemonsV2PathParams, options: RiidoQueryOptions<DeviceDaemonListResponse> = {}) => listAIAgentDeviceDaemonsV2QueryOptions(config, params, options),
              invalidate: (queryClient: QueryClient, params: ListAIAgentDeviceDaemonsV2PathParams) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceDaemonsV2QueryKey(params) }),
              invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceDaemonsV2QueryKeyRoot() }),
              prefetch: (queryClient: QueryClient, params: ListAIAgentDeviceDaemonsV2PathParams, options?: RiidoQueryOptions<DeviceDaemonListResponse>) => queryClient.prefetchQuery(listAIAgentDeviceDaemonsV2QueryOptions(config, params, options)),
            },
          },
          runtimes: {
            request: (params: ListAIAgentDeviceRuntimesV2PathParams, options?: RiidoRequestOptions) => listAIAgentDeviceRuntimesV2(config, params, options),
            queryKeyRoot: listAIAgentDeviceRuntimesV2QueryKeyRoot,
            queryKey: listAIAgentDeviceRuntimesV2QueryKey,
            query: (params: ListAIAgentDeviceRuntimesV2PathParams, options: RiidoQueryOptions<DeviceRuntimeListResponse> = {}) => listAIAgentDeviceRuntimesV2QueryOptions(config, params, options),
            queryOptions: (params: ListAIAgentDeviceRuntimesV2PathParams, options: RiidoQueryOptions<DeviceRuntimeListResponse> = {}) => listAIAgentDeviceRuntimesV2QueryOptions(config, params, options),
            invalidate: (queryClient: QueryClient, params: ListAIAgentDeviceRuntimesV2PathParams) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesV2QueryKey(params) }),
            invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesV2QueryKeyRoot() }),
            prefetch: (queryClient: QueryClient, params: ListAIAgentDeviceRuntimesV2PathParams, options?: RiidoQueryOptions<DeviceRuntimeListResponse>) => queryClient.prefetchQuery(listAIAgentDeviceRuntimesV2QueryOptions(config, params, options)),
          },
        },
        events: {
          stream: {
            request: (params: StreamAIAgentClientEventsV2PathParams, options?: RiidoRequestOptions) => streamAIAgentClientEventsV2(config, params, options),
            queryKeyRoot: streamAIAgentClientEventsV2QueryKeyRoot,
            queryKey: streamAIAgentClientEventsV2QueryKey,
            query: (params: StreamAIAgentClientEventsV2PathParams, options: RiidoQueryOptions<Response> = {}) => streamAIAgentClientEventsV2QueryOptions(config, params, options),
            queryOptions: (params: StreamAIAgentClientEventsV2PathParams, options: RiidoQueryOptions<Response> = {}) => streamAIAgentClientEventsV2QueryOptions(config, params, options),
            invalidate: (queryClient: QueryClient, params: StreamAIAgentClientEventsV2PathParams) => queryClient.invalidateQueries({ queryKey: streamAIAgentClientEventsV2QueryKey(params) }),
            invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: streamAIAgentClientEventsV2QueryKeyRoot() }),
            prefetch: (queryClient: QueryClient, params: StreamAIAgentClientEventsV2PathParams, options?: RiidoQueryOptions<Response>) => queryClient.prefetchQuery(streamAIAgentClientEventsV2QueryOptions(config, params, options)),
          },
        },
        onboarding: {
          fixtures: {
            request: (params: ListAIAgentOnboardingFixturesV2PathParams, options?: RiidoRequestOptions) => listAIAgentOnboardingFixturesV2(config, params, options),
            queryKeyRoot: listAIAgentOnboardingFixturesV2QueryKeyRoot,
            queryKey: listAIAgentOnboardingFixturesV2QueryKey,
            query: (params: ListAIAgentOnboardingFixturesV2PathParams, options: RiidoQueryOptions<AgentOnboardingFixtureListResponse> = {}) => listAIAgentOnboardingFixturesV2QueryOptions(config, params, options),
            queryOptions: (params: ListAIAgentOnboardingFixturesV2PathParams, options: RiidoQueryOptions<AgentOnboardingFixtureListResponse> = {}) => listAIAgentOnboardingFixturesV2QueryOptions(config, params, options),
            invalidate: (queryClient: QueryClient, params: ListAIAgentOnboardingFixturesV2PathParams) => queryClient.invalidateQueries({ queryKey: listAIAgentOnboardingFixturesV2QueryKey(params) }),
            invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentOnboardingFixturesV2QueryKeyRoot() }),
            prefetch: (queryClient: QueryClient, params: ListAIAgentOnboardingFixturesV2PathParams, options?: RiidoQueryOptions<AgentOnboardingFixtureListResponse>) => queryClient.prefetchQuery(listAIAgentOnboardingFixturesV2QueryOptions(config, params, options)),
            createAgent: {
              request: (params: CreateAIAgentFromOnboardingFixtureV2PathParams, body: CreateOnboardingAgentRequest, options?: RiidoRequestOptions) => createAIAgentFromOnboardingFixtureV2(config, params, body, options),
              mutationKey: createAIAgentFromOnboardingFixtureV2MutationKey,
              mutation: (options: RiidoMutationOptions<AgentClientRecordResponseV2, CreateAIAgentFromOnboardingFixtureV2MutationVariables> = {}) => createAIAgentFromOnboardingFixtureV2MutationOptions(config, options),
              mutationOptions: (options: RiidoMutationOptions<AgentClientRecordResponseV2, CreateAIAgentFromOnboardingFixtureV2MutationVariables> = {}) => createAIAgentFromOnboardingFixtureV2MutationOptions(config, options),
              invalidates: {
                aiAgentBootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }),
                aiAgentDevicesRuntimes: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesV2QueryKeyRoot() }),
                aiAgentTasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }),
                all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentDeviceRuntimesV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() })]),
              },
            },
          },
        },
        profileThumbnails: {
          uploads: {
            create: {
              request: (params: CreateAIAgentProfileThumbnailUploadV2PathParams, body: CreateAgentProfileThumbnailUploadRequest, options?: RiidoRequestOptions) => createAIAgentProfileThumbnailUploadV2(config, params, body, options),
              mutationKey: createAIAgentProfileThumbnailUploadV2MutationKey,
              mutation: (options: RiidoMutationOptions<AgentProfileThumbnailUploadResponse, CreateAIAgentProfileThumbnailUploadV2MutationVariables> = {}) => createAIAgentProfileThumbnailUploadV2MutationOptions(config, options),
              mutationOptions: (options: RiidoMutationOptions<AgentProfileThumbnailUploadResponse, CreateAIAgentProfileThumbnailUploadV2MutationVariables> = {}) => createAIAgentProfileThumbnailUploadV2MutationOptions(config, options),
              invalidates: {
              },
            },
          },
        },
        runs: {
          reads: {
            request: (params: ListAIAgentRunReadsV2PathParams, options?: RiidoRequestOptions) => listAIAgentRunReadsV2(config, params, options),
            queryKeyRoot: listAIAgentRunReadsV2QueryKeyRoot,
            queryKey: listAIAgentRunReadsV2QueryKey,
            query: (params: ListAIAgentRunReadsV2PathParams, options: RiidoQueryOptions<AIAgentRunReadsResponse> = {}) => listAIAgentRunReadsV2QueryOptions(config, params, options),
            queryOptions: (params: ListAIAgentRunReadsV2PathParams, options: RiidoQueryOptions<AIAgentRunReadsResponse> = {}) => listAIAgentRunReadsV2QueryOptions(config, params, options),
            invalidate: (queryClient: QueryClient, params: ListAIAgentRunReadsV2PathParams) => queryClient.invalidateQueries({ queryKey: listAIAgentRunReadsV2QueryKey(params) }),
            invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentRunReadsV2QueryKeyRoot() }),
            prefetch: (queryClient: QueryClient, params: ListAIAgentRunReadsV2PathParams, options?: RiidoQueryOptions<AIAgentRunReadsResponse>) => queryClient.prefetchQuery(listAIAgentRunReadsV2QueryOptions(config, params, options)),
          },
        },
        tasks: {
          agentAssignments: {
            create: {
              request: (params: CreateAIAgentTaskAgentAssignmentV2PathParams, body: AssignAIAgentTaskRequest, options?: RiidoRequestOptions) => createAIAgentTaskAgentAssignmentV2(config, params, body, options),
              mutationKey: createAIAgentTaskAgentAssignmentV2MutationKey,
              mutation: (options: RiidoMutationOptions<AIAgentTaskActionResponse, CreateAIAgentTaskAgentAssignmentV2MutationVariables> = {}) => createAIAgentTaskAgentAssignmentV2MutationOptions(config, options),
              mutationOptions: (options: RiidoMutationOptions<AIAgentTaskActionResponse, CreateAIAgentTaskAgentAssignmentV2MutationVariables> = {}) => createAIAgentTaskAgentAssignmentV2MutationOptions(config, options),
              invalidates: {
                aiAgentBootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }),
                aiAgentTasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }),
                aiAgentTasksThreads: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKeyRoot() }),
                aiAgentTasksAssignedAgentProfiles: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot() }),
                aiAgentTasksThreadStreamSubscription: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentTaskThreadStreamSubscriptionV2QueryKeyRoot() }),
                all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: getAIAgentTaskThreadStreamSubscriptionV2QueryKeyRoot() })]),
              },
            },
            delete: {
              request: (params: DeleteAIAgentTaskAgentAssignmentV2PathParams, body: DeleteAIAgentTaskAgentAssignmentRequest, options?: RiidoRequestOptions) => deleteAIAgentTaskAgentAssignmentV2(config, params, body, options),
              mutationKey: deleteAIAgentTaskAgentAssignmentV2MutationKey,
              mutation: (options: RiidoMutationOptions<AIAgentTaskActionResponse, DeleteAIAgentTaskAgentAssignmentV2MutationVariables> = {}) => deleteAIAgentTaskAgentAssignmentV2MutationOptions(config, options),
              mutationOptions: (options: RiidoMutationOptions<AIAgentTaskActionResponse, DeleteAIAgentTaskAgentAssignmentV2MutationVariables> = {}) => deleteAIAgentTaskAgentAssignmentV2MutationOptions(config, options),
              invalidates: {
                aiAgentBootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }),
                aiAgentTasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }),
                aiAgentTasksThreads: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKeyRoot() }),
                aiAgentTasksAssignedAgentProfiles: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot() }),
                aiAgentTasksThreadStreamSubscription: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentTaskThreadStreamSubscriptionV2QueryKeyRoot() }),
                all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: getAIAgentTaskThreadStreamSubscriptionV2QueryKeyRoot() })]),
              },
            },
            stop: {
              request: (params: StopAIAgentTaskAgentAssignmentV2PathParams, options?: RiidoRequestOptions) => stopAIAgentTaskAgentAssignmentV2(config, params, options),
              mutationKey: stopAIAgentTaskAgentAssignmentV2MutationKey,
              mutation: (options: RiidoMutationOptions<AIAgentTaskActionResponse, StopAIAgentTaskAgentAssignmentV2MutationVariables> = {}) => stopAIAgentTaskAgentAssignmentV2MutationOptions(config, options),
              mutationOptions: (options: RiidoMutationOptions<AIAgentTaskActionResponse, StopAIAgentTaskAgentAssignmentV2MutationVariables> = {}) => stopAIAgentTaskAgentAssignmentV2MutationOptions(config, options),
              invalidates: {
                aiAgentBootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }),
                aiAgentTasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }),
                aiAgentTasksThreads: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKeyRoot() }),
                aiAgentTasksAssignedAgentProfiles: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot() }),
                aiAgentTasksThreadStreamSubscription: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentTaskThreadStreamSubscriptionV2QueryKeyRoot() }),
                all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: getAIAgentTaskThreadStreamSubscriptionV2QueryKeyRoot() })]),
              },
            },
          },
          assign: {
            request: (params: AssignAIAgentTaskV2PathParams, body: AssignAIAgentTaskRequest, options?: RiidoRequestOptions) => assignAIAgentTaskV2(config, params, body, options),
            mutationKey: assignAIAgentTaskV2MutationKey,
            mutation: (options: RiidoMutationOptions<AIAgentTaskActionResponse, AssignAIAgentTaskV2MutationVariables> = {}) => assignAIAgentTaskV2MutationOptions(config, options),
            mutationOptions: (options: RiidoMutationOptions<AIAgentTaskActionResponse, AssignAIAgentTaskV2MutationVariables> = {}) => assignAIAgentTaskV2MutationOptions(config, options),
            invalidates: {
              aiAgentBootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }),
              aiAgentTasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }),
              aiAgentTasksThreads: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKeyRoot() }),
              aiAgentTasksAssignedAgentProfiles: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot() }),
              all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot() })]),
            },
          },
          assignableAgents: {
            request: (params: ListAIAgentTaskAssignableAgentsV2PathParams, options?: RiidoRequestOptions) => listAIAgentTaskAssignableAgentsV2(config, params, options),
            queryKeyRoot: listAIAgentTaskAssignableAgentsV2QueryKeyRoot,
            queryKey: listAIAgentTaskAssignableAgentsV2QueryKey,
            query: (params: ListAIAgentTaskAssignableAgentsV2PathParams, options: RiidoQueryOptions<AgentClientListResponseV2> = {}) => listAIAgentTaskAssignableAgentsV2QueryOptions(config, params, options),
            queryOptions: (params: ListAIAgentTaskAssignableAgentsV2PathParams, options: RiidoQueryOptions<AgentClientListResponseV2> = {}) => listAIAgentTaskAssignableAgentsV2QueryOptions(config, params, options),
            invalidate: (queryClient: QueryClient, params: ListAIAgentTaskAssignableAgentsV2PathParams) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKey(params) }),
            invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }),
            prefetch: (queryClient: QueryClient, params: ListAIAgentTaskAssignableAgentsV2PathParams, options?: RiidoQueryOptions<AgentClientListResponseV2>) => queryClient.prefetchQuery(listAIAgentTaskAssignableAgentsV2QueryOptions(config, params, options)),
          },
          assignedAgentProfiles: {
            request: (params: ListWorkspaceAssignedAgentProfilesV2PathParams, options?: RiidoRequestOptions) => listWorkspaceAssignedAgentProfilesV2(config, params, options),
            queryKeyRoot: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot,
            queryKey: listWorkspaceAssignedAgentProfilesV2QueryKey,
            query: (params: ListWorkspaceAssignedAgentProfilesV2PathParams, options: RiidoQueryOptions<AssignedAgentProfileMapResponse> = {}) => listWorkspaceAssignedAgentProfilesV2QueryOptions(config, params, options),
            queryOptions: (params: ListWorkspaceAssignedAgentProfilesV2PathParams, options: RiidoQueryOptions<AssignedAgentProfileMapResponse> = {}) => listWorkspaceAssignedAgentProfilesV2QueryOptions(config, params, options),
            invalidate: (queryClient: QueryClient, params: ListWorkspaceAssignedAgentProfilesV2PathParams) => queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKey(params) }),
            invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot() }),
            prefetch: (queryClient: QueryClient, params: ListWorkspaceAssignedAgentProfilesV2PathParams, options?: RiidoQueryOptions<AssignedAgentProfileMapResponse>) => queryClient.prefetchQuery(listWorkspaceAssignedAgentProfilesV2QueryOptions(config, params, options)),
          },
          onboardingCompletion: {
            create: {
              request: (params: CompleteAIAgentOnboardingTaskV2PathParams, body: CompleteAIAgentOnboardingTaskRequest, options?: RiidoRequestOptions) => completeAIAgentOnboardingTaskV2(config, params, body, options),
              mutationKey: completeAIAgentOnboardingTaskV2MutationKey,
              mutation: (options: RiidoMutationOptions<AIAgentTaskActionResponse, CompleteAIAgentOnboardingTaskV2MutationVariables> = {}) => completeAIAgentOnboardingTaskV2MutationOptions(config, options),
              mutationOptions: (options: RiidoMutationOptions<AIAgentTaskActionResponse, CompleteAIAgentOnboardingTaskV2MutationVariables> = {}) => completeAIAgentOnboardingTaskV2MutationOptions(config, options),
              invalidates: {
                aiAgentBootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }),
                aiAgentTasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }),
                aiAgentTasksThreads: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKeyRoot() }),
                aiAgentTasksAssignedAgentProfiles: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot() }),
                aiAgentTasksThreadStreamSubscription: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentTaskThreadStreamSubscriptionV2QueryKeyRoot() }),
                v3AiAgentTasksThreads: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadHistoryV3QueryKeyRoot() }),
                all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: getAIAgentTaskThreadStreamSubscriptionV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadHistoryV3QueryKeyRoot() })]),
              },
            },
          },
          stop: {
            request: (params: StopAIAgentTaskV2PathParams, body: StopAIAgentTaskRequest, options?: RiidoRequestOptions) => stopAIAgentTaskV2(config, params, body, options),
            mutationKey: stopAIAgentTaskV2MutationKey,
            mutation: (options: RiidoMutationOptions<AIAgentTaskActionResponse, StopAIAgentTaskV2MutationVariables> = {}) => stopAIAgentTaskV2MutationOptions(config, options),
            mutationOptions: (options: RiidoMutationOptions<AIAgentTaskActionResponse, StopAIAgentTaskV2MutationVariables> = {}) => stopAIAgentTaskV2MutationOptions(config, options),
            invalidates: {
              aiAgentBootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }),
              aiAgentTasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }),
              aiAgentTasksThreads: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKeyRoot() }),
              aiAgentTasksAssignedAgentProfiles: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot() }),
              all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot() })]),
            },
          },
          submitComment: {
            request: (params: SubmitAIAgentTaskCommentV2PathParams, body: SubmitAIAgentTaskCommentRequest, options?: RiidoRequestOptions) => submitAIAgentTaskCommentV2(config, params, body, options),
            mutationKey: submitAIAgentTaskCommentV2MutationKey,
            mutation: (options: RiidoMutationOptions<AIAgentTaskActionResponse, SubmitAIAgentTaskCommentV2MutationVariables> = {}) => submitAIAgentTaskCommentV2MutationOptions(config, options),
            mutationOptions: (options: RiidoMutationOptions<AIAgentTaskActionResponse, SubmitAIAgentTaskCommentV2MutationVariables> = {}) => submitAIAgentTaskCommentV2MutationOptions(config, options),
            invalidates: {
              aiAgentBootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }),
              aiAgentTasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }),
              aiAgentTasksThreads: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKeyRoot() }),
              aiAgentTasksAssignedAgentProfiles: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot() }),
              all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot() })]),
            },
          },
          threadMessages: {
            create: {
              request: (params: CreateAIAgentTaskThreadMessageV2PathParams, body: CreateAIAgentTaskThreadMessageRequest, options?: RiidoRequestOptions) => createAIAgentTaskThreadMessageV2(config, params, body, options),
              mutationKey: createAIAgentTaskThreadMessageV2MutationKey,
              mutation: (options: RiidoMutationOptions<AIAgentTaskActionResponse, CreateAIAgentTaskThreadMessageV2MutationVariables> = {}) => createAIAgentTaskThreadMessageV2MutationOptions(config, options),
              mutationOptions: (options: RiidoMutationOptions<AIAgentTaskActionResponse, CreateAIAgentTaskThreadMessageV2MutationVariables> = {}) => createAIAgentTaskThreadMessageV2MutationOptions(config, options),
              invalidates: {
                aiAgentBootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }),
                aiAgentTasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }),
                aiAgentTasksThreads: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKeyRoot() }),
                aiAgentTasksAssignedAgentProfiles: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot() }),
                all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot() })]),
              },
            },
            reactions: {
              add: {
                request: (params: AddAIAgentTaskThreadMessageReactionV2PathParams, body: AddAIAgentTaskThreadMessageReactionRequest, options?: RiidoRequestOptions) => addAIAgentTaskThreadMessageReactionV2(config, params, body, options),
                mutationKey: addAIAgentTaskThreadMessageReactionV2MutationKey,
                mutation: (options: RiidoMutationOptions<AIAgentTaskThreadMessageReactionsResponse, AddAIAgentTaskThreadMessageReactionV2MutationVariables> = {}) => addAIAgentTaskThreadMessageReactionV2MutationOptions(config, options),
                mutationOptions: (options: RiidoMutationOptions<AIAgentTaskThreadMessageReactionsResponse, AddAIAgentTaskThreadMessageReactionV2MutationVariables> = {}) => addAIAgentTaskThreadMessageReactionV2MutationOptions(config, options),
                invalidates: {
                  v3AiAgentTasksThreads: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadHistoryV3QueryKeyRoot() }),
                  all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadHistoryV3QueryKeyRoot() })]),
                },
              },
              delete: {
                request: (params: DeleteAIAgentTaskThreadMessageReactionV2PathParams, options?: RiidoRequestOptions) => deleteAIAgentTaskThreadMessageReactionV2(config, params, options),
                mutationKey: deleteAIAgentTaskThreadMessageReactionV2MutationKey,
                mutation: (options: RiidoMutationOptions<AIAgentTaskThreadMessageReactionsResponse, DeleteAIAgentTaskThreadMessageReactionV2MutationVariables> = {}) => deleteAIAgentTaskThreadMessageReactionV2MutationOptions(config, options),
                mutationOptions: (options: RiidoMutationOptions<AIAgentTaskThreadMessageReactionsResponse, DeleteAIAgentTaskThreadMessageReactionV2MutationVariables> = {}) => deleteAIAgentTaskThreadMessageReactionV2MutationOptions(config, options),
                invalidates: {
                  v3AiAgentTasksThreads: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadHistoryV3QueryKeyRoot() }),
                  all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadHistoryV3QueryKeyRoot() })]),
                },
              },
            },
          },
          threadStreamSubscription: {
            request: (params: GetAIAgentTaskThreadStreamSubscriptionV2PathParams, options?: RiidoRequestOptions) => getAIAgentTaskThreadStreamSubscriptionV2(config, params, options),
            queryKeyRoot: getAIAgentTaskThreadStreamSubscriptionV2QueryKeyRoot,
            queryKey: getAIAgentTaskThreadStreamSubscriptionV2QueryKey,
            query: (params: GetAIAgentTaskThreadStreamSubscriptionV2PathParams, options: RiidoQueryOptions<AIAgentTaskThreadStreamSubscriptionResponse> = {}) => getAIAgentTaskThreadStreamSubscriptionV2QueryOptions(config, params, options),
            queryOptions: (params: GetAIAgentTaskThreadStreamSubscriptionV2PathParams, options: RiidoQueryOptions<AIAgentTaskThreadStreamSubscriptionResponse> = {}) => getAIAgentTaskThreadStreamSubscriptionV2QueryOptions(config, params, options),
            invalidate: (queryClient: QueryClient, params: GetAIAgentTaskThreadStreamSubscriptionV2PathParams) => queryClient.invalidateQueries({ queryKey: getAIAgentTaskThreadStreamSubscriptionV2QueryKey(params) }),
            invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentTaskThreadStreamSubscriptionV2QueryKeyRoot() }),
            prefetch: (queryClient: QueryClient, params: GetAIAgentTaskThreadStreamSubscriptionV2PathParams, options?: RiidoQueryOptions<AIAgentTaskThreadStreamSubscriptionResponse>) => queryClient.prefetchQuery(getAIAgentTaskThreadStreamSubscriptionV2QueryOptions(config, params, options)),
          },
          threads: {
            request: (params: ListAIAgentTaskThreadsV2PathParams, options?: RiidoRequestOptions) => listAIAgentTaskThreadsV2(config, params, options),
            queryKeyRoot: listAIAgentTaskThreadsV2QueryKeyRoot,
            queryKey: listAIAgentTaskThreadsV2QueryKey,
            query: (params: ListAIAgentTaskThreadsV2PathParams, options: RiidoQueryOptions<AIAgentTaskThreadCollectionResponse> = {}) => listAIAgentTaskThreadsV2QueryOptions(config, params, options),
            queryOptions: (params: ListAIAgentTaskThreadsV2PathParams, options: RiidoQueryOptions<AIAgentTaskThreadCollectionResponse> = {}) => listAIAgentTaskThreadsV2QueryOptions(config, params, options),
            invalidate: (queryClient: QueryClient, params: ListAIAgentTaskThreadsV2PathParams) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKey(params) }),
            invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKeyRoot() }),
            prefetch: (queryClient: QueryClient, params: ListAIAgentTaskThreadsV2PathParams, options?: RiidoQueryOptions<AIAgentTaskThreadCollectionResponse>) => queryClient.prefetchQuery(listAIAgentTaskThreadsV2QueryOptions(config, params, options)),
          },
          unassign: {
            request: (params: UnassignAIAgentTaskV2PathParams, body: UnassignAIAgentTaskRequest, options?: RiidoRequestOptions) => unassignAIAgentTaskV2(config, params, body, options),
            mutationKey: unassignAIAgentTaskV2MutationKey,
            mutation: (options: RiidoMutationOptions<AIAgentTaskActionResponse, UnassignAIAgentTaskV2MutationVariables> = {}) => unassignAIAgentTaskV2MutationOptions(config, options),
            mutationOptions: (options: RiidoMutationOptions<AIAgentTaskActionResponse, UnassignAIAgentTaskV2MutationVariables> = {}) => unassignAIAgentTaskV2MutationOptions(config, options),
            invalidates: {
              aiAgentBootstrap: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }),
              aiAgentTasksAssignableAgents: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }),
              aiAgentTasksThreads: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKeyRoot() }),
              aiAgentTasksAssignedAgentProfiles: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot() }),
              all: (queryClient: QueryClient) => Promise.all([queryClient.invalidateQueries({ queryKey: getAIAgentClientBootstrapV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskAssignableAgentsV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadsV2QueryKeyRoot() }), queryClient.invalidateQueries({ queryKey: listWorkspaceAssignedAgentProfilesV2QueryKeyRoot() })]),
            },
          },
        },
      },
    },
    v3: {
      aiAgent: {
        tasks: {
          threads: {
            request: (params: ListAIAgentTaskThreadHistoryV3PathParams, options?: RiidoRequestOptions) => listAIAgentTaskThreadHistoryV3(config, params, options),
            queryKeyRoot: listAIAgentTaskThreadHistoryV3QueryKeyRoot,
            queryKey: listAIAgentTaskThreadHistoryV3QueryKey,
            query: (params: ListAIAgentTaskThreadHistoryV3PathParams, options: RiidoQueryOptions<AIAgentTaskThreadHistoryCollectionResponse> = {}) => listAIAgentTaskThreadHistoryV3QueryOptions(config, params, options),
            queryOptions: (params: ListAIAgentTaskThreadHistoryV3PathParams, options: RiidoQueryOptions<AIAgentTaskThreadHistoryCollectionResponse> = {}) => listAIAgentTaskThreadHistoryV3QueryOptions(config, params, options),
            invalidate: (queryClient: QueryClient, params: ListAIAgentTaskThreadHistoryV3PathParams) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadHistoryV3QueryKey(params) }),
            invalidateAll: (queryClient: QueryClient) => queryClient.invalidateQueries({ queryKey: listAIAgentTaskThreadHistoryV3QueryKeyRoot() }),
            prefetch: (queryClient: QueryClient, params: ListAIAgentTaskThreadHistoryV3PathParams, options?: RiidoQueryOptions<AIAgentTaskThreadHistoryCollectionResponse>) => queryClient.prefetchQuery(listAIAgentTaskThreadHistoryV3QueryOptions(config, params, options)),
          },
        },
      },
    },
  };
}
