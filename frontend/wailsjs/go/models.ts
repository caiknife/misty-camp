export namespace enums {
	
	export enum Event {
	    TaskStart = "task-start",
	    TaskFinish = "task-finish",
	    FileDownload = "file-download",
	}

}

export namespace types {
	
	export class Preference {
	    currentDownloadPath: string;
	    maxDownloads: number;
	    useProxy: boolean;
	    proxyUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new Preference(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currentDownloadPath = source["currentDownloadPath"];
	        this.maxDownloads = source["maxDownloads"];
	        this.useProxy = source["useProxy"];
	        this.proxyUrl = source["proxyUrl"];
	    }
	}

}

