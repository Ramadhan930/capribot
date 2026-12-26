export namespace main {
	
	export class ReasonResult {
	    response: string;
	    valid: boolean;
	    reasonType: string;
	    mood: string;
	
	    static createFrom(source: any = {}) {
	        return new ReasonResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.response = source["response"];
	        this.valid = source["valid"];
	        this.reasonType = source["reasonType"];
	        this.mood = source["mood"];
	    }
	}

}

