export type Module = "inquiry" | "assessment" | "treatment" | "education";
export const modules: { id: Module; name: string }[] = [
  { id: "inquiry", name: "康复问诊" },
  { id: "assessment", name: "康复评定" },
  { id: "treatment", name: "康复治疗" },
  { id: "education", name: "康复宣教" },
];
export interface User {
  id?: string;
  sub?: string;
  username: string;
  role: string;
  display_name?: string;
  student_id?: string;
}
export interface Semester {
  id: string;
  name: string;
  academic_year: string;
  term: string;
  is_active: boolean | number;
  is_archived: boolean | number;
  created_at: string;
  archived_at?: string | null;
}
export interface ClassRoom {
  id: string;
  name: string;
  grade: string;
  major: string;
  teacher: string;
  semester_id: string;
  is_archived: boolean | number;
  created_at: string;
}
export interface Student {
  id: string;
  sid: string;
  name: string;
  sex: string;
  class_id: string;
  semester_id: string;
  status: string;
  created_at: string;
  last_login_at?: string | null;
}
export interface Taxon {
  id: string;
  name: string;
  sort_order?: number;
  enabled?: boolean;
  rehab_type_id?: string;
}
export interface Case {
  created_by?: string;
  id: string;
  title: string;
  rehab_type_id: string;
  rehab_type?: string;
  disease_id: string;
  difficulty: string;
  source?: string;
  status?: string;
  patient: Record<string, string | number>;
  content: Record<string, string>;
  tags: string[];
  created_at?: string;
  updated_at?: string;
}
export interface Assignment {
  id: string;
  title: string;
  case_id: string;
  semester_id?: string;
  deadline: string | null;
  status: string;
  class_ids?: string[];
  created_at?: string;
  case_title?: string;
  exam_minutes?: number;
  exam_started?: boolean;
  journey_version_id?: string | null;
  journey_stage?: string;
}
export interface Dimension {
  id?: string;
  module?: Module;
  name: string;
  score?: number;
  max?: number;
  max_score?: number;
  sort_order?: number;
  enabled?: boolean;
  evidence?: string;
}
export interface Message {
  id?: string;
  role: string;
  text: string;
  created_at?: string;
}
export interface Point {
  weight?: number;
  required?: boolean;
  id: string;
  name: string;
  status: string;
  hit: boolean | null;
  evidence?: string;
  reason?: string;
}
export interface AssessmentGroup {
  name: string;
  rows: { name: string; reason: string }[];
}
export interface Plan {
  issue: string;
  basis: string;
  op: string;
}
export interface PatientReaction {
  turn: number;
  questionIndex: number;
  replyIndex: number;
  before: string;
  mood: string;
  level: number;
  trustBefore: number;
  cooperationBefore: number;
  trust: number;
  cooperation: number;
  reason: string;
  question: string;
  concern: string;
  response: string;
}
export interface Defense {
  questions: string[];
  answers?: string[];
  feedback?: string;
}
export interface Exercise {
  name: string;
  criteria: string;
  observation: string;
  reference?: number;
  value?: number;
  analysis?: string;
}
export interface CommentEntry {
  index: number;
  role: string;
  time: string;
  text: string;
}
export interface Payload {
  journey_id?: string;
  journey?: import("./journey").JourneyView;
  comments?: CommentEntry[];
  revision_of?: string;
  coachUses?: number;
  defense?: Defense;
  simulation?: Exercise[];
  origin?: string;
  originTurn?: number;
  timeline?: PatientReaction[];
  session_id?: string;
  messages?: Message[];
  infoPoints?: Point[];
  dimensions?: AssessmentGroup[];
  shortTerm?: string;
  longTerm?: string;
  notes?: string;
  plan?: Plan[];
  version?: number;
  goals?: string[];
  transcript?: (Partial<import("./education").EducationTurn> & {
    question: string;
    answer: string;
  })[];
}
export interface Submission {
  id: string;
  student_id: string;
  case_id: string;
  assignment_id: string | null;
  module: Module;
  payload: Payload;
  dimensions: Dimension[];
  suggestions: string[];
  ai_score: number | null;
  teacher_score: number | null;
  score: number | null;
  elapsed_seconds: number;
  submitted_at: string;
}
export interface Bootstrap {
  semesters: Semester[];
  classes: ClassRoom[];
  students: Student[];
  rehab_types: Taxon[];
  diseases: Taxon[];
  cases: Case[];
  assignments: Assignment[];
  submissions: Submission[];
  dimensions: Dimension[];
  grading: Record<string, unknown>;
}
export interface Guidance {
  mood?: string;
  trust?: number;
  cooperation?: number;
  purpose?: string;
  feedback?: string;
  next_questions?: string[];
  suggested_questions?: string[];
  questions?: string[];
  [key: string]: unknown;
}
