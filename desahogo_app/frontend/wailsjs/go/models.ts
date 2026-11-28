export namespace application {
	
	export class CleanFailure {
	    path: string;
	    reason: string;
	
	    static createFrom(source: any = {}) {
	        return new CleanFailure(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.reason = source["reason"];
	    }
	}
	export class TargetPreview {
	    id: string;
	    name: string;
	    description: string;
	    path: string;
	    bytes: number;
	    items: number;
	
	    static createFrom(source: any = {}) {
	        return new TargetPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.path = source["path"];
	        this.bytes = source["bytes"];
	        this.items = source["items"];
	    }
	}
	export class CleanPreview {
	    targets: TargetPreview[];
	    totalBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new CleanPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.targets = this.convertValues(source["targets"], TargetPreview);
	        this.totalBytes = source["totalBytes"];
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
	export class CleanResult {
	    movedBytes: number;
	    movedItems: number;
	    failures: CleanFailure[];
	
	    static createFrom(source: any = {}) {
	        return new CleanResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.movedBytes = source["movedBytes"];
	        this.movedItems = source["movedItems"];
	        this.failures = this.convertValues(source["failures"], CleanFailure);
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

export namespace desktop {
	
	export class Overview {
	    diskTotal: number;
	    diskFree: number;
	    hasFullDiskAccess: boolean;
	    home: string;
	    categories: domain.Category[];
	
	    static createFrom(source: any = {}) {
	        return new Overview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.diskTotal = source["diskTotal"];
	        this.diskFree = source["diskFree"];
	        this.hasFullDiskAccess = source["hasFullDiskAccess"];
	        this.home = source["home"];
	        this.categories = this.convertValues(source["categories"], domain.Category);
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

export namespace domain {
	
	export class Category {
	    id: string;
	    name: string;
	    description: string;
	    color: string;
	    reclaimable: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Category(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.color = source["color"];
	        this.reclaimable = source["reclaimable"];
	    }
	}

}

