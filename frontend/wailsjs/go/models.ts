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
	    name_manual: boolean;
	    model_manual: boolean;
	    comment: string;
	    community: string;
	    timeout: number;
	    page_count: number;
	    deltas: number[];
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
	        this.name_manual = source["name_manual"];
	        this.model_manual = source["model_manual"];
	        this.comment = source["comment"];
	        this.community = source["community"];
	        this.timeout = source["timeout"];
	        this.page_count = source["page_count"];
	        this.deltas = source["deltas"];
	        this.status = source["status"];
	        this.status_msg = source["status_msg"];
	        this.last_poll = source["last_poll"];
	        this.warning = source["warning"];
	        this.critical = source["critical"];
	        this.thresholds_enabled = source["thresholds_enabled"];
	    }
	}
	export class PrinterLookupResult {
	    name: string;
	    model: string;
	    page_count: number;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new PrinterLookupResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.model = source["model"];
	        this.page_count = source["page_count"];
	        this.error = source["error"];
	    }
	}
	export class PrinterUpdateDTO {
	    ip: string;
	    name: string;
	    model: string;
	    name_manual: boolean;
	    model_manual: boolean;
	    comment: string;
	    community: string;
	    timeout: number;
	    thresholds_enabled: boolean;
	    warning: number;
	    critical: number;
	
	    static createFrom(source: any = {}) {
	        return new PrinterUpdateDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ip = source["ip"];
	        this.name = source["name"];
	        this.model = source["model"];
	        this.name_manual = source["name_manual"];
	        this.model_manual = source["model_manual"];
	        this.comment = source["comment"];
	        this.community = source["community"];
	        this.timeout = source["timeout"];
	        this.thresholds_enabled = source["thresholds_enabled"];
	        this.warning = source["warning"];
	        this.critical = source["critical"];
	    }
	}

}

