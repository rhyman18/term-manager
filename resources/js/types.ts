export interface Session {
    id: string;
    shortcut_id: number | null;
    workspace_id: number | null;
    name: string;
    command: string;
    cwd: string;
    position: number;
    started_at: string;
    alive: boolean;
    stopped: boolean;
}

export interface Workspace {
    id: number;
    name: string;
    sort: number;
    shortcut_ids: number[];
    deleted_at: string | null;
}

export interface Shortcut {
    id: number;
    group_id: number | null;
    name: string;
    command: string;
    cwd: string;
    env: Record<string, string> | null;
    keywords: string;
    favorite: boolean;
    sort: number;
    last_used_at: string | null;
    deleted_at: string | null;
    created_at: string;
}

export interface Group {
    id: number;
    name: string;
    sort: number;
    collapsed: boolean;
    deleted_at: string | null;
}

export interface Trash {
    shortcuts: Shortcut[];
    groups: Group[];
    workspaces: Workspace[];
}

export interface Settings {
    wall_view: string;
    sidebar_workspaces: number;
    sidebar_shortcuts: number;
    alert_keywords: string;
    notifications: boolean;
}

export interface SharedProps {
    [key: string]: unknown;
    name: string;
    host: string;
    sf_mono: boolean;
    sessions: Session[];
    workspaces: Workspace[];
    shortcuts: Shortcut[];
    settings: Settings;
}

export interface Relaunch {
    shortcut_id: number | null;
    workspace_id: number | null;
    name: string;
    command: string;
    cwd: string;
}

export type View = 'all' | 'none' | number;
