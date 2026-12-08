export namespace main {
	
	export class FileInfo {
	    name: string;
	    path: string;
	    sizeBytes: number;
	    format: string;
	    codec: string;
	    sampleRate: number;
	    channels: number;
	    bitDepth: number;
	    frames: number;
	    durationMs: number;
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FileInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.sizeBytes = source["sizeBytes"];
	        this.format = source["format"];
	        this.codec = source["codec"];
	        this.sampleRate = source["sampleRate"];
	        this.channels = source["channels"];
	        this.bitDepth = source["bitDepth"];
	        this.frames = source["frames"];
	        this.durationMs = source["durationMs"];
	        this.truncated = source["truncated"];
	    }
	}
	export class WaveformData {
	    start: number;
	    end: number;
	    columns: number;
	    channels: number[][];
	
	    static createFrom(source: any = {}) {
	        return new WaveformData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.start = source["start"];
	        this.end = source["end"];
	        this.columns = source["columns"];
	        this.channels = source["channels"];
	    }
	}

}

