export namespace models {
	
	export class Finding {
	    Severity: string;
	    Category: string;
	    Message: string;
	    File: string;
	    Line: number;
	
	    static createFrom(source: any = {}) {
	        return new Finding(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Severity = source["Severity"];
	        this.Category = source["Category"];
	        this.Message = source["Message"];
	        this.File = source["File"];
	        this.Line = source["Line"];
	    }
	}

}

