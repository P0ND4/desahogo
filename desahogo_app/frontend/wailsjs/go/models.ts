export namespace autoclean {
	
	export class AutoCleanSourceResult {
	    id: string;
	    freedBytes: number;
	    items: number;
	    failures: number;
	    skipped: string;
	
	    static createFrom(source: any = {}) {
	        return new AutoCleanSourceResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.freedBytes = source["freedBytes"];
	        this.items = source["items"];
	        this.failures = source["failures"];
	        this.skipped = source["skipped"];
	    }
	}
	export class AutoCleanRun {
	    atMs: number;
	    trigger: string;
	    freedBytes: number;
	    items: number;
	    failures: number;
	    sources: AutoCleanSourceResult[];
	
	    static createFrom(source: any = {}) {
	        return new AutoCleanRun(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.atMs = source["atMs"];
	        this.trigger = source["trigger"];
	        this.freedBytes = source["freedBytes"];
	        this.items = source["items"];
	        this.failures = source["failures"];
	        this.sources = this.convertValues(source["sources"], AutoCleanSourceResult);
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
	export class AutoCleanSettings {
	    enabled: boolean;
	    frequency: string;
	    weekday: number;
	    day: number;
	    hour: number;
	    minute: number;
	    sources: string[];
	
	    static createFrom(source: any = {}) {
	        return new AutoCleanSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.frequency = source["frequency"];
	        this.weekday = source["weekday"];
	        this.day = source["day"];
	        this.hour = source["hour"];
	        this.minute = source["minute"];
	        this.sources = source["sources"];
	    }
	}
	export class AutoCleanSource {
	    id: string;
	    kind: string;
	    default: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AutoCleanSource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.default = source["default"];
	    }
	}
	
	export class AutoCleanStatus {
	    enabled: boolean;
	    running: boolean;
	    nextRunMs: number;
	    lastRunMs: number;
	    runs: AutoCleanRun[];
	    sources: AutoCleanSource[];
	
	    static createFrom(source: any = {}) {
	        return new AutoCleanStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.running = source["running"];
	        this.nextRunMs = source["nextRunMs"];
	        this.lastRunMs = source["lastRunMs"];
	        this.runs = this.convertValues(source["runs"], AutoCleanRun);
	        this.sources = this.convertValues(source["sources"], AutoCleanSource);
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

export namespace category {
	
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

export namespace clean {
	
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
	    failures: ports.CleanFailure[];
	
	    static createFrom(source: any = {}) {
	        return new CleanResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.movedBytes = source["movedBytes"];
	        this.movedItems = source["movedItems"];
	        this.failures = this.convertValues(source["failures"], ports.CleanFailure);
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
	    categories: category.Category[];
	
	    static createFrom(source: any = {}) {
	        return new Overview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.diskTotal = source["diskTotal"];
	        this.diskFree = source["diskFree"];
	        this.hasFullDiskAccess = source["hasFullDiskAccess"];
	        this.home = source["home"];
	        this.categories = this.convertValues(source["categories"], category.Category);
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

export namespace duplicates {
	
	export class DuplicateFile {
	    path: string;
	    bytes: number;
	    modifiedMs: number;
	    keep: boolean;
	    cloned: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DuplicateFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.bytes = source["bytes"];
	        this.modifiedMs = source["modifiedMs"];
	        this.keep = source["keep"];
	        this.cloned = source["cloned"];
	    }
	}
	export class DuplicateGroup {
	    id: string;
	    bytes: number;
	    wastedBytes: number;
	    files: DuplicateFile[];
	    cloned: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DuplicateGroup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.bytes = source["bytes"];
	        this.wastedBytes = source["wastedBytes"];
	        this.files = this.convertValues(source["files"], DuplicateFile);
	        this.cloned = source["cloned"];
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
	export class DuplicatesReport {
	    groups: DuplicateGroup[];
	    totalWastedBytes: number;
	    filesExamined: number;
	    errors: number;
	    durationMs: number;
	    scannedAtMs: number;
	    cloneAware: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DuplicatesReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.groups = this.convertValues(source["groups"], DuplicateGroup);
	        this.totalWastedBytes = source["totalWastedBytes"];
	        this.filesExamined = source["filesExamined"];
	        this.errors = source["errors"];
	        this.durationMs = source["durationMs"];
	        this.scannedAtMs = source["scannedAtMs"];
	        this.cloneAware = source["cloneAware"];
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
	export class DuplicatesTrashResult {
	    movedBytes: number;
	    movedItems: number;
	    failures: ports.CleanFailure[];
	    report: DuplicatesReport;
	
	    static createFrom(source: any = {}) {
	        return new DuplicatesTrashResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.movedBytes = source["movedBytes"];
	        this.movedItems = source["movedItems"];
	        this.failures = this.convertValues(source["failures"], ports.CleanFailure);
	        this.report = this.convertValues(source["report"], DuplicatesReport);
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
	
	export class CategoryDelta {
	    category: string;
	    color: string;
	    before: number;
	    after: number;
	    delta: number;
	
	    static createFrom(source: any = {}) {
	        return new CategoryDelta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.category = source["category"];
	        this.color = source["color"];
	        this.before = source["before"];
	        this.after = source["after"];
	        this.delta = source["delta"];
	    }
	}
	export class FolderDelta {
	    path: string;
	    display: string;
	    before: number;
	    after: number;
	    delta: number;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new FolderDelta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.display = source["display"];
	        this.before = source["before"];
	        this.after = source["after"];
	        this.delta = source["delta"];
	        this.status = source["status"];
	    }
	}
	export class FreeSample {
	    // Go type: time
	    at: any;
	    free: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new FreeSample(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.at = this.convertValues(source["at"], null);
	        this.free = source["free"];
	        this.total = source["total"];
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
	export class SnapshotSummary {
	    id: string;
	    // Go type: time
	    takenAt: any;
	    diskTotal: number;
	    diskFree: number;
	    scannedBytes: number;
	    scannedFiles: number;
	
	    static createFrom(source: any = {}) {
	        return new SnapshotSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.takenAt = this.convertValues(source["takenAt"], null);
	        this.diskTotal = source["diskTotal"];
	        this.diskFree = source["diskFree"];
	        this.scannedBytes = source["scannedBytes"];
	        this.scannedFiles = source["scannedFiles"];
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
	export class GrowthReport {
	    from: SnapshotSummary;
	    to: SnapshotSummary;
	    days: number;
	    freeDelta: number;
	    scannedDelta: number;
	    categories: CategoryDelta[];
	    grew: FolderDelta[];
	    shrank: FolderDelta[];
	
	    static createFrom(source: any = {}) {
	        return new GrowthReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = this.convertValues(source["from"], SnapshotSummary);
	        this.to = this.convertValues(source["to"], SnapshotSummary);
	        this.days = source["days"];
	        this.freeDelta = source["freeDelta"];
	        this.scannedDelta = source["scannedDelta"];
	        this.categories = this.convertValues(source["categories"], CategoryDelta);
	        this.grew = this.convertValues(source["grew"], FolderDelta);
	        this.shrank = this.convertValues(source["shrank"], FolderDelta);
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

export namespace ports {
	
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

}

export namespace recommendations {
	
	export class RecommendationItem {
	    path: string;
	    name: string;
	    bytes: number;
	    modifiedMs: number;
	    group: string;
	    lastUsedMs: number;
	    command: string;
	    deselected: boolean;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new RecommendationItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.bytes = source["bytes"];
	        this.modifiedMs = source["modifiedMs"];
	        this.group = source["group"];
	        this.lastUsedMs = source["lastUsedMs"];
	        this.command = source["command"];
	        this.deselected = source["deselected"];
	        this.note = source["note"];
	    }
	}
	export class Recommendation {
	    id: string;
	    kind: string;
	    bytes: number;
	    items: RecommendationItem[];
	    commands: string[];
	    selectable: boolean;
	    permanent: boolean;
	    needsAdmin: boolean;
	    available: boolean;
	    actionable: boolean;
	    reason: string;
	    detail: string;
	    snapshots: string[];
	    purgeableBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new Recommendation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.bytes = source["bytes"];
	        this.items = this.convertValues(source["items"], RecommendationItem);
	        this.commands = source["commands"];
	        this.selectable = source["selectable"];
	        this.permanent = source["permanent"];
	        this.needsAdmin = source["needsAdmin"];
	        this.available = source["available"];
	        this.actionable = source["actionable"];
	        this.reason = source["reason"];
	        this.detail = source["detail"];
	        this.snapshots = source["snapshots"];
	        this.purgeableBytes = source["purgeableBytes"];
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
	
	export class RecommendationResult {
	    freedBytes: number;
	    items: number;
	    failures: ports.CleanFailure[];
	    ran: string[];
	    usedAdmin: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RecommendationResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.freedBytes = source["freedBytes"];
	        this.items = source["items"];
	        this.failures = this.convertValues(source["failures"], ports.CleanFailure);
	        this.ran = source["ran"];
	        this.usedAdmin = source["usedAdmin"];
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
	export class RecommendationsReport {
	    recommendations: Recommendation[];
	    totalBytes: number;
	    analyzedAtMs: number;
	
	    static createFrom(source: any = {}) {
	        return new RecommendationsReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.recommendations = this.convertValues(source["recommendations"], Recommendation);
	        this.totalBytes = source["totalBytes"];
	        this.analyzedAtMs = source["analyzedAtMs"];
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

export namespace scan {
	
	export class HistoryOverview {
	    snapshots: history.SnapshotSummary[];
	    samples: history.FreeSample[];
	    defaultFromId: string;
	    home: string;
	
	    static createFrom(source: any = {}) {
	        return new HistoryOverview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.snapshots = this.convertValues(source["snapshots"], history.SnapshotSummary);
	        this.samples = this.convertValues(source["samples"], history.FreeSample);
	        this.defaultFromId = source["defaultFromId"];
	        this.home = source["home"];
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
	export class SpaceItem {
	    path: string;
	    name: string;
	    kind: string;
	    bytes: number;
	    files: number;
	    items: number;
	    category: string;
	    color: string;
	
	    static createFrom(source: any = {}) {
	        return new SpaceItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.kind = source["kind"];
	        this.bytes = source["bytes"];
	        this.files = source["files"];
	        this.items = source["items"];
	        this.category = source["category"];
	        this.color = source["color"];
	    }
	}
	export class SpaceFolder {
	    path: string;
	    name: string;
	    bytes: number;
	    files: number;
	    children: SpaceItem[];
	
	    static createFrom(source: any = {}) {
	        return new SpaceFolder(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.bytes = source["bytes"];
	        this.files = source["files"];
	        this.children = this.convertValues(source["children"], SpaceItem);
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

export namespace settings {
	
	export class Settings {
	    thresholdGB: number;
	    alertsEnabled: boolean;
	    showInMenuBar: boolean;
	    keepInMenuBar: boolean;
	    openAtLogin: boolean;
	    autoClean: autoclean.AutoCleanSettings;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.thresholdGB = source["thresholdGB"];
	        this.alertsEnabled = source["alertsEnabled"];
	        this.showInMenuBar = source["showInMenuBar"];
	        this.keepInMenuBar = source["keepInMenuBar"];
	        this.openAtLogin = source["openAtLogin"];
	        this.autoClean = this.convertValues(source["autoClean"], autoclean.AutoCleanSettings);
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

export namespace uninstaller {
	
	export class AppLeftover {
	    path: string;
	    kind: string;
	    bytes: number;
	    matchedBy: string;
	
	    static createFrom(source: any = {}) {
	        return new AppLeftover(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.kind = source["kind"];
	        this.bytes = source["bytes"];
	        this.matchedBy = source["matchedBy"];
	    }
	}
	export class InstalledApp {
	    path: string;
	    name: string;
	    bundleId: string;
	    version: string;
	    bytes: number;
	    lastUsedMs: number;
	    running: boolean;
	    removable: boolean;
	
	    static createFrom(source: any = {}) {
	        return new InstalledApp(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.bundleId = source["bundleId"];
	        this.version = source["version"];
	        this.bytes = source["bytes"];
	        this.lastUsedMs = source["lastUsedMs"];
	        this.running = source["running"];
	        this.removable = source["removable"];
	    }
	}
	export class AppDetail {
	    app: InstalledApp;
	    leftovers: AppLeftover[];
	    totalBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new AppDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.app = this.convertValues(source["app"], InstalledApp);
	        this.leftovers = this.convertValues(source["leftovers"], AppLeftover);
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
	
	
	export class UninstallResult {
	    appMoved: boolean;
	    movedBytes: number;
	    movedItems: number;
	    failures: ports.CleanFailure[];
	
	    static createFrom(source: any = {}) {
	        return new UninstallResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appMoved = source["appMoved"];
	        this.movedBytes = source["movedBytes"];
	        this.movedItems = source["movedItems"];
	        this.failures = this.convertValues(source["failures"], ports.CleanFailure);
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

export namespace volume {
	
	export class Volume {
	    name: string;
	    mount: string;
	    fsType: string;
	    totalBytes: number;
	    freeBytes: number;
	    network: boolean;
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new Volume(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.mount = source["mount"];
	        this.fsType = source["fsType"];
	        this.totalBytes = source["totalBytes"];
	        this.freeBytes = source["freeBytes"];
	        this.network = source["network"];
	        this.warnings = source["warnings"];
	    }
	}

}

