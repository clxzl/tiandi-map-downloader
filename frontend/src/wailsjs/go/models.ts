export namespace storage {

	export class UserPreference {
	    bounds: number[];
	    minZoom: number;
	    maxZoom: number;
	    layerType: string;

	    static createFrom(source: any = {}) {
	        return new UserPreference(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bounds = source["bounds"];
	        this.minZoom = source["minZoom"];
	        this.maxZoom = source["maxZoom"];
	        this.layerType = source["layerType"];
	    }
	}

}

export namespace main {
	
	export class AppConfig {
	    workers: number;
	    outputDirectory: string;
	    timeDelay: number;
	
	    static createFrom(source: any = {}) {
	        return new AppConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workers = source["workers"];
	        this.outputDirectory = source["outputDirectory"];
	        this.timeDelay = source["timeDelay"];
	    }
	}
	export class DownloadRequest {
	    name: string;
	    url: string;
	    layerType: string;
	    format: string;
	    minZoom: number;
	    maxZoom: number;
	    bounds: number[];
	    workers: number;
	    savePipe: number;
	    timeDelay: number;
	    output: string;
	
	    static createFrom(source: any = {}) {
	        return new DownloadRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.url = source["url"];
	        this.layerType = source["layerType"];
	        this.format = source["format"];
	        this.minZoom = source["minZoom"];
	        this.maxZoom = source["maxZoom"];
	        this.bounds = source["bounds"];
	        this.workers = source["workers"];
	        this.savePipe = source["savePipe"];
	        this.timeDelay = source["timeDelay"];
	        this.output = source["output"];
	    }
	}
	export class DownloadTask {
	    id: string;
	    name: string;
	    layerType: string;
	    status: string;
	    progress: number;
	    current: number;
	    total: number;
	    speed: number;
	    message: string;
	    outputDir: string;
	    error: string;
	    // Go type: time
	    startTime: any;
	    // Go type: time
	    endTime: any;
	
	    static createFrom(source: any = {}) {
	        return new DownloadTask(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.layerType = source["layerType"];
	        this.status = source["status"];
	        this.progress = source["progress"];
	        this.current = source["current"];
	        this.total = source["total"];
	        this.speed = source["speed"];
	        this.message = source["message"];
	        this.outputDir = source["outputDir"];
	        this.error = source["error"];
	        this.startTime = this.convertValues(source["startTime"], null);
	        this.endTime = this.convertValues(source["endTime"], null);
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
	export class OutputFileInfo {
	    name: string;
	    path: string;
	    size: number;
	    // Go type: time
	    modTime: any;
	    isDir: boolean;
	
	    static createFrom(source: any = {}) {
	        return new OutputFileInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.size = source["size"];
	        this.modTime = this.convertValues(source["modTime"], null);
	        this.isDir = source["isDir"];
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
	export class TileEstimate {
	    tileCount: number;
	    estimatedSize: number;
	    minZoom: number;
	    maxZoom: number;
	
	    static createFrom(source: any = {}) {
	        return new TileEstimate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tileCount = source["tileCount"];
	        this.estimatedSize = source["estimatedSize"];
	        this.minZoom = source["minZoom"];
	        this.maxZoom = source["maxZoom"];
	    }
	}

}

