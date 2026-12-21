export namespace ai {
	
	export class Message {
	    role: string;
	    content: string;
	
	    static createFrom(source: any = {}) {
	        return new Message(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.role = source["role"];
	        this.content = source["content"];
	    }
	}
	export class Preset {
	    id: string;
	    name: string;
	    baseUrl: string;
	    model: string;
	    keyRequired: boolean;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new Preset(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.baseUrl = source["baseUrl"];
	        this.model = source["model"];
	        this.keyRequired = source["keyRequired"];
	        this.note = source["note"];
	    }
	}
	export class Suggestion {
	    title: string;
	    description: string;
	    keywords: string[];
	
	    static createFrom(source: any = {}) {
	        return new Suggestion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.description = source["description"];
	        this.keywords = source["keywords"];
	    }
	}

}

export namespace auth {
	
	export class OAuthInfo {
	    clientId: string;
	    clientSecret?: string;
	    redirect: string;
	    tokenUrl: string;
	    revocationUrl?: string;
	    refreshToken?: string;
	    // Go type: time
	    expiresAt?: any;
	    scope?: string;
	
	    static createFrom(source: any = {}) {
	        return new OAuthInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.clientId = source["clientId"];
	        this.clientSecret = source["clientSecret"];
	        this.redirect = source["redirect"];
	        this.tokenUrl = source["tokenUrl"];
	        this.revocationUrl = source["revocationUrl"];
	        this.refreshToken = source["refreshToken"];
	        this.expiresAt = this.convertValues(source["expiresAt"], null);
	        this.scope = source["scope"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Credential {
	    origin: string;
	    kind: string;
	    cookie?: string;
	    token?: string;
	    username?: string;
	    password?: string;
	    allowHttp?: boolean;
	    oauth?: OAuthInfo;
	
	    static createFrom(source: any = {}) {
	        return new Credential(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.origin = source["origin"];
	        this.kind = source["kind"];
	        this.cookie = source["cookie"];
	        this.token = source["token"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.allowHttp = source["allowHttp"];
	        this.oauth = this.convertValues(source["oauth"], OAuthInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Info {
	    origin: string;
	    kind: string;
	    username?: string;
	    allowHttp?: boolean;
	    oauth?: boolean;
	    scope?: string;
	
	    static createFrom(source: any = {}) {
	        return new Info(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.origin = source["origin"];
	        this.kind = source["kind"];
	        this.username = source["username"];
	        this.allowHttp = source["allowHttp"];
	        this.oauth = source["oauth"];
	        this.scope = source["scope"];
	    }
	}

}

export namespace bookmarks {
	
	export class Bookmark {
	    id: string;
	    folderId: string;
	    title: string;
	    url: string;
	    description: string;
	    keywords: string[];
	    // Go type: time
	    created: any;
	    // Go type: time
	    updated: any;
	
	    static createFrom(source: any = {}) {
	        return new Bookmark(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.folderId = source["folderId"];
	        this.title = source["title"];
	        this.url = source["url"];
	        this.description = source["description"];
	        this.keywords = source["keywords"];
	        this.created = this.convertValues(source["created"], null);
	        this.updated = this.convertValues(source["updated"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Folder {
	    id: string;
	    parentId: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new Folder(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.parentId = source["parentId"];
	        this.name = source["name"];
	    }
	}
	export class ImportResult {
	    folders: number;
	    bookmarks: number;
	    duplicates: number;
	    skipped: number;
	    canceled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ImportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.folders = source["folders"];
	        this.bookmarks = source["bookmarks"];
	        this.duplicates = source["duplicates"];
	        this.skipped = source["skipped"];
	        this.canceled = source["canceled"];
	    }
	}

}

export namespace browser {
	
	export class HistoryItem {
	    url: string;
	    title: string;
	
	    static createFrom(source: any = {}) {
	        return new HistoryItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.title = source["title"];
	    }
	}
	export class TabHistory {
	    items: HistoryItem[];
	    current: number;
	
	    static createFrom(source: any = {}) {
	        return new TabHistory(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], HistoryItem);
	        this.current = source["current"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace core {
	
	export class AIAnswer {
	    text: string;
	    html: string;
	    source: string;
	    millis: number;
	
	    static createFrom(source: any = {}) {
	        return new AIAnswer(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.html = source["html"];
	        this.source = source["source"];
	        this.millis = source["millis"];
	    }
	}
	export class AIEdit {
	    text: string;
	    note: string;
	    source: string;
	    millis: number;
	
	    static createFrom(source: any = {}) {
	        return new AIEdit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.note = source["note"];
	        this.source = source["source"];
	        this.millis = source["millis"];
	    }
	}
	export class AIInfo {
	    presets: ai.Preset[];
	    preset: string;
	    baseUrl: string;
	    model: string;
	    configured: boolean;
	    hasKey: boolean;
	    consented: boolean;
	    deviceNote: string;
	    contextRunes: number;
	
	    static createFrom(source: any = {}) {
	        return new AIInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.presets = this.convertValues(source["presets"], ai.Preset);
	        this.preset = source["preset"];
	        this.baseUrl = source["baseUrl"];
	        this.model = source["model"];
	        this.configured = source["configured"];
	        this.hasKey = source["hasKey"];
	        this.consented = source["consented"];
	        this.deviceNote = source["deviceNote"];
	        this.contextRunes = source["contextRunes"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AIInput {
	    preset: string;
	    baseUrl: string;
	    model: string;
	    consent: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AIInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.preset = source["preset"];
	        this.baseUrl = source["baseUrl"];
	        this.model = source["model"];
	        this.consent = source["consent"];
	    }
	}
	export class AISummary {
	    html: string;
	    source: string;
	    millis: number;
	
	    static createFrom(source: any = {}) {
	        return new AISummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.html = source["html"];
	        this.source = source["source"];
	        this.millis = source["millis"];
	    }
	}
	export class ActionInfo {
	    id: string;
	    name: string;
	    icon: string;
	    mode: string;
	    method: string;
	    host: string;
	    fingerprint: string;
	
	    static createFrom(source: any = {}) {
	        return new ActionInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.icon = source["icon"];
	        this.mode = source["mode"];
	        this.method = source["method"];
	        this.host = source["host"];
	        this.fingerprint = source["fingerprint"];
	    }
	}
	export class ActionInput {
	    url: string;
	    title: string;
	    source: string;
	    selection: string;
	
	    static createFrom(source: any = {}) {
	        return new ActionInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.title = source["title"];
	        this.source = source["source"];
	        this.selection = source["selection"];
	    }
	}
	export class ActionResult {
	    mode: string;
	    url: string;
	    text: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new ActionResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.url = source["url"];
	        this.text = source["text"];
	        this.message = source["message"];
	    }
	}
	export class BookmarkItem {
	    bookmark: bookmarks.Bookmark;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new BookmarkItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bookmark = this.convertValues(source["bookmark"], bookmarks.Bookmark);
	        this.path = source["path"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class BookmarkSettings {
	    backend: string;
	    root: string;
	    connected: boolean;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new BookmarkSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.backend = source["backend"];
	        this.root = source["root"];
	        this.connected = source["connected"];
	        this.error = source["error"];
	    }
	}
	export class ChatTurn {
	    role: string;
	    text: string;
	    html: string;
	    source: string;
	    millis: number;
	
	    static createFrom(source: any = {}) {
	        return new ChatTurn(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.role = source["role"];
	        this.text = source["text"];
	        this.html = source["html"];
	        this.source = source["source"];
	        this.millis = source["millis"];
	    }
	}
	export class ConnectOffer {
	    origin: string;
	    known: boolean;
	    available: boolean;
	    reason: string;
	    scopes: string[];
	    signedIn: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ConnectOffer(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.origin = source["origin"];
	        this.known = source["known"];
	        this.available = source["available"];
	        this.reason = source["reason"];
	        this.scopes = source["scopes"];
	        this.signedIn = source["signedIn"];
	    }
	}
	export class ConnectStarted {
	    id: string;
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new ConnectStarted(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.url = source["url"];
	    }
	}
	export class Converted {
	    title: string;
	    source: string;
	    html: string;
	    how: string;
	    model: string;
	    millis: number;
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Converted(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.source = source["source"];
	        this.html = source["html"];
	        this.how = source["how"];
	        this.model = source["model"];
	        this.millis = source["millis"];
	        this.truncated = source["truncated"];
	    }
	}
	export class FileEntry {
	    name: string;
	    path: string;
	    url: string;
	    folder: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FileEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.url = source["url"];
	        this.folder = source["folder"];
	    }
	}
	export class FilingInput {
	    id: string;
	    title: string;
	    url: string;
	    description: string;
	    keywords: string[];
	
	    static createFrom(source: any = {}) {
	        return new FilingInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.url = source["url"];
	        this.description = source["description"];
	        this.keywords = source["keywords"];
	    }
	}
	export class FolderChoice {
	    id: string;
	    folder: string;
	
	    static createFrom(source: any = {}) {
	        return new FolderChoice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.folder = source["folder"];
	    }
	}
	export class FolderList {
	    path: string;
	    home: string;
	    entries: FileEntry[];
	
	    static createFrom(source: any = {}) {
	        return new FolderList(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.home = source["home"];
	        this.entries = this.convertValues(source["entries"], FileEntry);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Move {
	    id: string;
	    folder: string;
	
	    static createFrom(source: any = {}) {
	        return new Move(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.folder = source["folder"];
	    }
	}
	export class MoveResult {
	    moved: number;
	    created: number;
	    failed: string[];
	
	    static createFrom(source: any = {}) {
	        return new MoveResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.moved = source["moved"];
	        this.created = source["created"];
	        this.failed = source["failed"];
	    }
	}
	export class NavItem {
	    name: string;
	    url: string;
	    description: string;
	    items: NavItem[];
	
	    static createFrom(source: any = {}) {
	        return new NavItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.url = source["url"];
	        this.description = source["description"];
	        this.items = this.convertValues(source["items"], NavItem);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class NewDocumentResult {
	    canceled: boolean;
	    page: page.Page;
	
	    static createFrom(source: any = {}) {
	        return new NewDocumentResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.canceled = source["canceled"];
	        this.page = this.convertValues(source["page"], page.Page);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PageFit {
	    runes: number;
	    limit: number;
	    fixed: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PageFit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.runes = source["runes"];
	        this.limit = source["limit"];
	        this.fixed = source["fixed"];
	    }
	}
	export class StyleInfo {
	    id: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new StyleInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	    }
	}

}

export namespace fetch {
	
	export class Header {
	    name: string;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new Header(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.value = source["value"];
	    }
	}
	export class Entry {
	    id: number;
	    // Go type: time
	    time: any;
	    method: string;
	    url: string;
	    status: number;
	    statusText: string;
	    proto: string;
	    contentType: string;
	    durationMs: number;
	    bytes: number;
	    reqHeaders: Header[];
	    respHeaders: Header[];
	    reqBody: string;
	    respBody: string;
	    bodyCut: boolean;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new Entry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.time = this.convertValues(source["time"], null);
	        this.method = source["method"];
	        this.url = source["url"];
	        this.status = source["status"];
	        this.statusText = source["statusText"];
	        this.proto = source["proto"];
	        this.contentType = source["contentType"];
	        this.durationMs = source["durationMs"];
	        this.bytes = source["bytes"];
	        this.reqHeaders = this.convertValues(source["reqHeaders"], Header);
	        this.respHeaders = this.convertValues(source["respHeaders"], Header);
	        this.reqBody = source["reqBody"];
	        this.respBody = source["respBody"];
	        this.bodyCut = source["bodyCut"];
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace history {
	
	export class Entry {
	    url: string;
	    title: string;
	    // Go type: time
	    time: any;
	
	    static createFrom(source: any = {}) {
	        return new Entry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.title = source["title"];
	        this.time = this.convertValues(source["time"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace page {
	
	export class Link {
	    text: string;
	    href: string;
	
	    static createFrom(source: any = {}) {
	        return new Link(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.href = source["href"];
	    }
	}
	export class NewPage {
	    name: string;
	    template: string;
	
	    static createFrom(source: any = {}) {
	        return new NewPage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.template = source["template"];
	    }
	}
	export class Page {
	    url: string;
	    kind: string;
	    status: number;
	    contentType: string;
	    title: string;
	    html: string;
	    source: string;
	    links: Link[];
	    favicon: string;
	    markdownOf: string;
	    negotiated: boolean;
	    ownAddress: string;
	    editUrl: string;
	    imagesUrl: string;
	    canAdd: boolean;
	    newPages: NewPage[];
	    canDelete: boolean;
	    navigatorUrl: string;
	    etag: string;
	    error: string;
	    submitted: boolean;
	    submittedNote: string;
	    origin: string;
	    authScheme: string;
	    canBack: boolean;
	    canForward: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Page(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.kind = source["kind"];
	        this.status = source["status"];
	        this.contentType = source["contentType"];
	        this.title = source["title"];
	        this.html = source["html"];
	        this.source = source["source"];
	        this.links = this.convertValues(source["links"], Link);
	        this.favicon = source["favicon"];
	        this.markdownOf = source["markdownOf"];
	        this.negotiated = source["negotiated"];
	        this.ownAddress = source["ownAddress"];
	        this.editUrl = source["editUrl"];
	        this.imagesUrl = source["imagesUrl"];
	        this.canAdd = source["canAdd"];
	        this.newPages = this.convertValues(source["newPages"], NewPage);
	        this.canDelete = source["canDelete"];
	        this.navigatorUrl = source["navigatorUrl"];
	        this.etag = source["etag"];
	        this.error = source["error"];
	        this.submitted = source["submitted"];
	        this.submittedNote = source["submittedNote"];
	        this.origin = source["origin"];
	        this.authScheme = source["authScheme"];
	        this.canBack = source["canBack"];
	        this.canForward = source["canForward"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

