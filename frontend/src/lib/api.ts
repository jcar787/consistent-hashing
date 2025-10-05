export type NodeID = string;

export interface NodesResponse {
    nodes: NodeID[];
}

export interface LookupResponse {
    key: string;
    owners: string[];
}

export interface ReplicationResponse {
    replication: number
}

export async function getNodes(): Promise<NodeID[]> {
    const res = await fetch("/api/nodes", { method: "GET"})
    if (!res.ok) {
        const text = await res.text().catch(() => "")
        throw new Error(`GET /api/nodes failed: ${res.status} ${text}`)
    }
    const data = (await res.json()) as NodesResponse;
    return data.nodes;
}

export async function addNode(id: string): Promise<void> {
    const res = await fetch("/api/nodes", {
        method: "POST",
        headers: {"Content-Type": "application/json"},
        body: JSON.stringify({ id })
    });
    if (!res.ok) {
        const text = await res.text().catch(() => "")
        throw new Error(`POST /api/nodes failed: ${res.status} ${text}`)
    }
}

export async function lookup(key: string): Promise<LookupResponse> {
    const res = await fetch(`/api/lookup?key=${encodeURIComponent(key)}`, {
        method: "GET"
    });
    if (!res.ok) {
        const text = await res.text().catch(() => "")
        throw new Error(`GET /api/lookup failed: ${res.status} ${text}`)
    }

    return (await res.json()) as LookupResponse;
}

export async function getReplication(): Promise<number> {
    const res = await fetch("/api/replication", { method: "GET" });
    if (!res.ok) {
        const text = await res.text().catch(() => "")
        throw new Error(`GET /api/replication failed: ${res.status} ${text}`);
    }
    const data = (await res.json()) as ReplicationResponse;
    return data.replication
}

export async function setReplication(replication: number): Promise<number> {
    const res = await fetch("/api/replication", {
        method: "POST",
        headers: {"Content-Type": "application/json"},
        body: JSON.stringify({ replication })
    });
    if (!res.ok) {
        const text = await res.text().catch(() => "")
        throw new Error(`POST /api/replication failed: ${res.status} ${text}`)
    }
    const data = (await res.json()) as ReplicationResponse
    return data.replication
}

export async function deleteNode(id: string): Promise<void> {
    const res = await fetch(`/api/nodes/${encodeURIComponent(id)}`, {
        method: "DELETE"
    });
    console.log(res)
    if (!res.ok) {
        const text = await res.text().catch(() => "")
        throw new Error(`DELETE /api/nodes/${id} failed: ${res.status} ${text}`)
    }
}

