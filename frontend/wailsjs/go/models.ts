export namespace main {
	
	export class AppSettingsDTO {
	    default_community: string;
	    default_timeout: number;
	    language: string;
	    theme: string;
	
	    static createFrom(source: any = {}) {
	        return new AppSettingsDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.default_community = source["default_community"];
	        this.default_timeout = source["default_timeout"];
	        this.language = source["language"];
	        this.theme = source["theme"];
	    }
	}
	export class PrinterDTO {
	    ip: string;
	    name: string;
	    model: string;
	    community: string;
	    timeout: number;
	    page_count: number;
	    delta: number;
	    status: string;
	    status_msg: string;
	    last_poll: string;
	    warning: number;
	    critical: number;
	    thresholds_enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PrinterDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ip = source["ip"];
	        this.name = source["name"];
	        this.model = source["model"];
	        this.community = source["community"];
	        this.timeout = source["timeout"];
	        this.page_count = source["page_count"];
	        this.delta = source["delta"];
	        this.status = source["status"];
	        this.status_msg = source["status_msg"];
	        this.last_poll = source["last_poll"];
	        this.warning = source["warning"];
	        this.critical = source["critical"];
	        this.thresholds_enabled = source["thresholds_enabled"];
	    }
	}

}

export namespace storage {
	
	export class Snapshot {
	    // Go type: time
	    date: any;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new Snapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = this.convertValues(source["date"], null);
	        this.count = source["count"];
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
	export class ThresholdConfig {
	    enabled: boolean;
	    warning: number;
	    critical: number;
	
	    static createFrom(source: any = {}) {
	        return new ThresholdConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.warning = source["warning"];
	        this.critical = source["critical"];
	    }
	}
	export class Printer {
	    ip: string;
	    name: string;
	    model: string;
	    community: string;
	    timeout: number;
	    thresholds: ThresholdConfig;
	    history: Snapshot[];
	    // Go type: time
	    added_at: any;
	    // Go type: time
	    last_poll?: any;
	
	    static createFrom(source: any = {}) {
	        return new Printer(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ip = source["ip"];
	        this.name = source["name"];
	        this.model = source["model"];
	        this.community = source["community"];
	        this.timeout = source["timeout"];
	        this.thresholds = this.convertValues(source["thresholds"], ThresholdConfig);
	        this.history = this.convertValues(source["history"], Snapshot);
	        this.added_at = this.convertValues(source["added_at"], null);
	        this.last_poll = this.convertValues(source["last_poll"], null);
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

