export namespace main {
	
	export class DashboardView {
	    mood: string;
	    streak: number;
	    best: number;
	    missedWeek: number;
	    recent: memory.RecentTask[];
	
	    static createFrom(source: any = {}) {
	        return new DashboardView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mood = source["mood"];
	        this.streak = source["streak"];
	        this.best = source["best"];
	        this.missedWeek = source["missedWeek"];
	        this.recent = this.convertValues(source["recent"], memory.RecentTask);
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
	export class TalkView {
	    reply: string;
	    expression: string;
	    intent: string;
	    action: string;
	    awaitingReason: boolean;
	    mood: string;
	
	    static createFrom(source: any = {}) {
	        return new TalkView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.reply = source["reply"];
	        this.expression = source["expression"];
	        this.intent = source["intent"];
	        this.action = source["action"];
	        this.awaitingReason = source["awaitingReason"];
	        this.mood = source["mood"];
	    }
	}

}

export namespace memory {
	
	export class ChatLine {
	    role: string;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new ChatLine(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.role = source["role"];
	        this.text = source["text"];
	    }
	}
	export class RecentTask {
	    title: string;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new RecentTask(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.status = source["status"];
	    }
	}

}

