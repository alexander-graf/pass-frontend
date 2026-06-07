export namespace main {
	
	export class BwField {
	    name: string;
	    value: string;
	    type: number;
	
	    static createFrom(source: any = {}) {
	        return new BwField(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.value = source["value"];
	        this.type = source["type"];
	    }
	}
	export class BwFolder {
	    id: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new BwFolder(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	    }
	}
	export class BwUri {
	    uri: string;
	
	    static createFrom(source: any = {}) {
	        return new BwUri(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.uri = source["uri"];
	    }
	}
	export class BwLoginData {
	    uris: BwUri[];
	    username: string;
	    password: string;
	    totp: string;
	
	    static createFrom(source: any = {}) {
	        return new BwLoginData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.uris = this.convertValues(source["uris"], BwUri);
	        this.username = source["username"];
	        this.password = source["password"];
	        this.totp = source["totp"];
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
	export class BwItem {
	    id: string;
	    folderId: string;
	    type: number;
	    name: string;
	    notes: string;
	    favorite: boolean;
	    login?: BwLoginData;
	    fields: BwField[];
	    folder: string;
	
	    static createFrom(source: any = {}) {
	        return new BwItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.folderId = source["folderId"];
	        this.type = source["type"];
	        this.name = source["name"];
	        this.notes = source["notes"];
	        this.favorite = source["favorite"];
	        this.login = this.convertValues(source["login"], BwLoginData);
	        this.fields = this.convertValues(source["fields"], BwField);
	        this.folder = source["folder"];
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
	export class BwItemInput {
	    name: string;
	    folderName: string;
	    password: string;
	    username: string;
	    urls: string[];
	    totp: string;
	    fields: BwField[];
	    notes: string;
	    type: number;
	
	    static createFrom(source: any = {}) {
	        return new BwItemInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.folderName = source["folderName"];
	        this.password = source["password"];
	        this.username = source["username"];
	        this.urls = source["urls"];
	        this.totp = source["totp"];
	        this.fields = this.convertValues(source["fields"], BwField);
	        this.notes = source["notes"];
	        this.type = source["type"];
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
	export class BwItemsResult {
	    items: BwItem[];
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new BwItemsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], BwItem);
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
	
	export class BwOpResult {
	    ok: boolean;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new BwOpResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.error = source["error"];
	    }
	}
	export class BwStatusResult {
	    status: string;
	    lastSync: string;
	    userEmail: string;
	    serverUrl: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new BwStatusResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.lastSync = source["lastSync"];
	        this.userEmail = source["userEmail"];
	        this.serverUrl = source["serverUrl"];
	        this.error = source["error"];
	    }
	}
	
	export class Entry {
	    name: string;
	    path: string;
	    folder: string;
	
	    static createFrom(source: any = {}) {
	        return new Entry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.folder = source["folder"];
	    }
	}
	export class Field {
	    key: string;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new Field(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.value = source["value"];
	    }
	}
	export class EntryDetail {
	    name: string;
	    password: string;
	    fields: Field[];
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new EntryDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.password = source["password"];
	        this.fields = this.convertValues(source["fields"], Field);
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
	
	export class SSHKeyPair {
	    privateKey: string;
	    publicKey: string;
	    fingerprint: string;
	    keyType: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new SSHKeyPair(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.privateKey = source["privateKey"];
	        this.publicKey = source["publicKey"];
	        this.fingerprint = source["fingerprint"];
	        this.keyType = source["keyType"];
	        this.error = source["error"];
	    }
	}
	export class Settings {
	    ignoredFolders: string[];
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ignoredFolders = source["ignoredFolders"];
	    }
	}

}

