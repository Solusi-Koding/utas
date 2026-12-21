export type User = {
  id: number;
  name: string;
  email: string;
  avatar_url: string | null;
};

export type AuthProviders = {
  google: boolean;
  password: boolean;
};

export type PostStatus = 'draft' | 'scheduled' | 'publishing' | 'published' | 'failed';

export type Media = {
  id: number;
  url: string;
  width: number;
  height: number;
  kind: 'upload' | 'composed' | 'ai';
  in_use?: boolean;
};

export type MediaListResponse = {
  data: Media[];
  meta: PaginationMeta;
  unused_count: number;
};

export type Metrics = {
  views: number;
  likes: number;
  replies: number;
  reposts: number;
  quotes: number;
  shares: number;
  fetched_at: string;
};

export type PostItem = {
  id: number;
  position: number;
  text: string;
  media: Media[];
  threads_media_id: string | null;
  permalink: string | null;
  metrics: Metrics | null;
};

export type CampaignRef = {
  id: number;
  name: string;
};

export type ReplyControl = '' | 'everyone' | 'accounts_you_follow' | 'mentioned_only';

export type Post = {
  id: number;
  title: string;
  status: PostStatus;
  source?: 'utas' | 'threads';
  topic_tag: string | null;
  reply_control?: ReplyControl;
  scheduled_at: string | null;
  published_at: string | null;
  error: string | null;
  permalink: string | null;
  items: PostItem[];
  metrics: Metrics | null;
  campaigns?: CampaignRef[];
  created_at: string;
  updated_at: string;
};

export type PostItemInput = {
  text: string;
  media_ids: number[];
};

export type PostInput = {
  title: string;
  topic_tag: string | null;
  reply_control?: ReplyControl;
  items: PostItemInput[];
  campaign_ids?: number[];
};

export type PaginationMeta = {
  page: number;
  per_page: number;
  total: number;
  last_page: number;
};

export type PostListCounts = {
  all: number;
  draft: number;
  scheduled: number;
  published: number;
  failed: number;
};

export type PostListResponse = {
  data: Post[];
  meta: PaginationMeta;
  counts?: PostListCounts;
};

export type AccountSummary = {
  connected: boolean;
  username: string | null;
  profile_picture_url: string | null;
  followers_count: number;
  token_expires_at: string | null;
};

export type StatusCounts = {
  draft: number;
  scheduled: number;
  published: number;
  failed: number;
};

export type PeriodTotals = {
  views: number;
  likes: number;
  replies: number;
  reposts: number;
  quotes: number;
  shares: number;
};

export type DashboardCampaign = {
  id: number;
  name: string;
  client_name: string;
  share_enabled: boolean;
  total_posts: number;
  published_count: number;
  views: number;
};

export type DashboardResponse = {
  account: AccountSummary;
  counts: StatusCounts;
  next_scheduled: Post[];
  recent_published: Post[];
  last_7_days: PeriodTotals;
  previous_7_days: PeriodTotals;
  daily: AnalyticsDailyPoint[];
  best_hour: AnalyticsBestHour | null;
  replies_open: number;
  ideas_open: number;
  latest_ideas?: Idea[];
  next_queue_slot: string | null;
  refreshed_at?: string | null;
  campaigns?: DashboardCampaign[];
  queue_slots: string[];
  setup: { threads: boolean; openai: boolean; first_post: boolean; published: boolean };
};

export type ScheduleResponse = {
  data: Post[];
};

export type ComposeBox = [number, number, number, number];

export type ComposeTheme = 'dark' | 'light' | 'paper';
export type ComposeRatio = '1:1' | '4:5';

export type ComposeInput = {
  source_id: number;
  target: ComposeBox;
  crop?: ComposeBox;
  big: string;
  line1: string;
  line2: string;
  label: string;
  accent: string;
  theme?: ComposeTheme;
  ratio?: ComposeRatio;
  enhance: boolean;
};

export type AiThreadInput = {
  brief: string;
  facts: string;
  count: number;
  media_ids: number[];
  use_top_hooks?: boolean;
};

export type AiThreadItem = {
  text: string;
  image_hint: string;
};

export type AiThreadResponse = {
  title: string;
  topic_tag: string | null;
  items: AiThreadItem[];
  hooks: string[];
  visuals?: VisualOptions | null;
};

export type VisualMode = 'generate' | 'edit' | 'html';
export type VisualSize = 'square' | 'portrait' | 'landscape';
export type VisualOptions = { mode: VisualMode; size: VisualSize; sources: Media[] };

export type AiRewriteInput = {
  text: string;
  instruction: string;
};

export type AiRewriteResponse = {
  text: string;
};

export type AiOverlayInput = {
  brief: string;
  media_id: number;
  focus: string;
};

export type AiOverlayResponse = {
  big: string;
  line1: string;
  line2: string;
};

export type AnalyticsDailyPoint = {
  date: string;
  views: number;
  likes: number;
  replies: number;
  reposts: number;
  quotes: number;
  followers: number;
};

export type AnalyticsBestHour = {
  hour: number;
  posts: number;
  avg_views: number;
};

export type AnalyticsTopicStat = {
  topic: string;
  posts: number;
  views: number;
  likes: number;
  replies: number;
  reposts: number;
  engagement_rate: number;
};

export type AnalyticsCampaignStat = {
  id: number;
  name: string;
  client_name: string;
  posts: number;
  views: number;
  likes: number;
  replies: number;
  reposts: number;
  quotes: number;
  shares: number;
  engagement_rate: number;
};

export type AnalyticsHeatmapCell = {
  day: number;
  hour: number;
  posts: number;
  avg_views: number;
};

export type AnalyticsLengthStat = {
  bucket: string;
  label: string;
  posts: number;
  avg_views: number;
};

export type AnalyticsSummaryResponse = {
  totals: PeriodTotals;
  previous: PeriodTotals;
  followers: {
    current: number;
    change: number;
  };
  daily: AnalyticsDailyPoint[];
  best_hours: AnalyticsBestHour[];
  heatmap?: AnalyticsHeatmapCell[];
  length_stats?: AnalyticsLengthStat[];
  topics?: AnalyticsTopicStat[];
  campaigns?: AnalyticsCampaignStat[];
  refreshed_at: string | null;
};

export type AnalyticsPostRow = {
  post: Post;
  metrics: Metrics;
  engagement_rate?: number;
};

export type AnalyticsPostsResponse = {
  data: AnalyticsPostRow[];
  meta?: PaginationMeta;
};

export type ReplyTemplate = {
  id: string;
  label: string;
  text: string;
};

export type SettingsResponse = {
  threads: {
    connected: boolean;
    user_id: string | null;
    username: string | null;
    profile_picture_url: string | null;
    token_expires_at: string | null;
    has_token: boolean;
  };
  openai: {
    has_key: boolean;
    model: string;
  };
  writing_style: string;
  default_topic_tag: string;
  cta_snippet?: string;
  reply_templates?: ReplyTemplate[];
  timezone: string;
  queue_slots: string[];
  enhancer: {
    available: boolean;
  };
};

export type SettingsUpdateInput = {
  threads_access_token?: string;
  openai_api_key?: string;
  openai_model?: string;
  writing_style?: string;
  default_topic_tag?: string;
  cta_snippet?: string;
  reply_templates?: ReplyTemplate[];
  timezone?: string;
  queue_slots?: string[];
};

export type Idea = {
  id: number;
  text: string;
  angle: string;
  used_at: string | null;
  created_at: string;
};

export type AiIdea = { hook: string; angle: string };

export type Reply = {
  id: number;
  post_id: number;
  post_item_id: number;
  username: string;
  text: string;
  permalink: string;
  replied_at: string;
  answer_text: string | null;
  answered_at: string | null;
  done_at: string | null;
  post_title: string;
  post_text: string;
};

export type IdeasListResponse = {
  data: Idea[];
  meta: PaginationMeta;
  counts: { open: number; used: number };
  angles: string[];
};

export type RepliesResponse = {
  data: Reply[];
  open: number;
  meta?: PaginationMeta;
  posts?: { id: number; title: string }[];
};

export type QueueNextResponse = { next: string | null; slots: string[]; message?: string };

export type CampaignSummary = {
  total_posts: number;
  published_count: number;
  scheduled_count: number;
  draft_count: number;
  failed_count: number;
  views: number;
  likes: number;
  replies: number;
  reposts: number;
  quotes: number;
  shares: number;
  engagement_rate: number;
  avg_views: number;
};

export type Campaign = {
  id: number;
  name: string;
  client_name: string;
  description: string;
  share_token: string | null;
  share_enabled: boolean;
  share_include_drafts: boolean;
  has_pin: boolean;
  target_views?: number;
  target_posts?: number;
  summary: CampaignSummary;
  created_at: string;
  updated_at: string;
};

export type CampaignListResponse = {
  data: Campaign[];
};

export type CampaignDetailResponse = {
  campaign: Campaign;
  posts: Post[];
};

export type PublicCampaignResponse = {
  locked: boolean;
  message?: string;
  campaign: {
    name: string;
    client_name: string;
    description?: string;
    share_include_drafts?: boolean;
    target_views?: number;
    target_posts?: number;
    summary?: CampaignSummary;
    updated_at?: string;
  };
  account?: {
    username: string | null;
    profile_picture_url: string | null;
    followers_count: number;
    timezone: string;
    insights_refreshed_at: string | null;
  };
  posts?: Post[];
};
