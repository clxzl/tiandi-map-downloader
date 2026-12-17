export namespace config {
	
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

}

export namespace main {
	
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

}

export namespace pb {
	
	export class ProgressBar {
	    Total: number;
	    RefreshRate: number;
	    ShowPercent: boolean;
	    ShowCounters: boolean;
	    ShowSpeed: boolean;
	    ShowTimeLeft: boolean;
	    ShowBar: boolean;
	    ShowFinalTime: boolean;
	    ShowElapsedTime: boolean;
	    Output: any;
	    NotPrint: boolean;
	    Units: number;
	    Width: number;
	    ForceWidth: boolean;
	    ManualUpdate: boolean;
	    AutoStat: boolean;
	    UnitsWidth: number;
	    TimeBoxWidth: number;
	    BarStart: string;
	    BarEnd: string;
	    Empty: string;
	    Current: string;
	    CurrentN: string;
	    AlwaysUpdate: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProgressBar(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Total = source["Total"];
	        this.RefreshRate = source["RefreshRate"];
	        this.ShowPercent = source["ShowPercent"];
	        this.ShowCounters = source["ShowCounters"];
	        this.ShowSpeed = source["ShowSpeed"];
	        this.ShowTimeLeft = source["ShowTimeLeft"];
	        this.ShowBar = source["ShowBar"];
	        this.ShowFinalTime = source["ShowFinalTime"];
	        this.ShowElapsedTime = source["ShowElapsedTime"];
	        this.Output = source["Output"];
	        this.NotPrint = source["NotPrint"];
	        this.Units = source["Units"];
	        this.Width = source["Width"];
	        this.ForceWidth = source["ForceWidth"];
	        this.ManualUpdate = source["ManualUpdate"];
	        this.AutoStat = source["AutoStat"];
	        this.UnitsWidth = source["UnitsWidth"];
	        this.TimeBoxWidth = source["TimeBoxWidth"];
	        this.BarStart = source["BarStart"];
	        this.BarEnd = source["BarEnd"];
	        this.Empty = source["Empty"];
	        this.Current = source["Current"];
	        this.CurrentN = source["CurrentN"];
	        this.AlwaysUpdate = source["AlwaysUpdate"];
	    }
	}

}

export namespace storage {
	
	export class UserPreference {
	    bounds: number[];
	    minZoom: number;
	    maxZoom: number;
	    layers: string[];
	    taskName: string;
	    workers: number;
	    outputDir: string;
	    selectedRegionAdcode?: string;
	
	    static createFrom(source: any = {}) {
	        return new UserPreference(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bounds = source["bounds"];
	        this.minZoom = source["minZoom"];
	        this.maxZoom = source["maxZoom"];
	        this.layers = source["layers"];
	        this.taskName = source["taskName"];
	        this.workers = source["workers"];
	        this.outputDir = source["outputDir"];
	        this.selectedRegionAdcode = source["selectedRegionAdcode"];
	    }
	}

}

export namespace task {
	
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
	export class Task {
	    ID: string;
	    Name: string;
	    Description: string;
	    File: string;
	    Min: number;
	    Max: number;
	    Layers: tilemap.Layer[];
	    TileMap: tilemap.TileMap;
	    Total: number;
	    Current: number;
	    Bar?: pb.ProgressBar;
	
	    static createFrom(source: any = {}) {
	        return new Task(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Name = source["Name"];
	        this.Description = source["Description"];
	        this.File = source["File"];
	        this.Min = source["Min"];
	        this.Max = source["Max"];
	        this.Layers = this.convertValues(source["Layers"], tilemap.Layer);
	        this.TileMap = this.convertValues(source["TileMap"], tilemap.TileMap);
	        this.Total = source["Total"];
	        this.Current = source["Current"];
	        this.Bar = this.convertValues(source["Bar"], pb.ProgressBar);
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

export namespace tilemap {
	
	export class Layer {
	    URL: string;
	    Zoom: number;
	    Count: number;
	    Collection: any[];
	
	    static createFrom(source: any = {}) {
	        return new Layer(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.URL = source["URL"];
	        this.Zoom = source["Zoom"];
	        this.Count = source["Count"];
	        this.Collection = source["Collection"];
	    }
	}
	export class TileMap {
	    ID: number;
	    Name: string;
	    Description: string;
	    Schema: string;
	    Min: number;
	    Max: number;
	    Format: string;
	    JSON: string;
	    URL: string;
	    Token: string;
	
	    static createFrom(source: any = {}) {
	        return new TileMap(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Name = source["Name"];
	        this.Description = source["Description"];
	        this.Schema = source["Schema"];
	        this.Min = source["Min"];
	        this.Max = source["Max"];
	        this.Format = source["Format"];
	        this.JSON = source["JSON"];
	        this.URL = source["URL"];
	        this.Token = source["Token"];
	    }
	}

}

