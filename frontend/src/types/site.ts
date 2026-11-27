export interface Site {
  id: number;
  user_id: number;
  name: string;
  url: string;
  created_at: string;
}

export interface CreateSiteRequest {
  name: string;
  url: string;
}

export interface UpdateSiteRequest {
  name?: string;
  url?: string;
}