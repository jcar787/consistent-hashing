import { useEffect, useState} from "react";
import { getNodes, addNode, lookup, getReplication, setReplication, deleteNode, type NodeID} from "./lib/api.ts";

export default function App() {
    const [nodes, setNodes] = useState<NodeID[]>([]);
    const[loading, setLoading] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [newNode, setNewNode] = useState("");
    const [lookupKey, setLookupKey] = useState("");
    const [lookupOwners, setLookupOwners] = useState<string[] | null>(null);
    const [lookupLoading, setLookupLoading] = useState(false);
    const [lookupError, setLookupError] = useState<string | null>(null);
    const [replication, setReplicationState] = useState(1);
    const [repLoading, setRepLoading] = useState(false);
    const [repError, setRepError] = useState<string | null>(null);
    const [deletingId, setDeletingId] = useState<string | null>(null);

    // load nodes on first render
    useEffect(() => {
        refreshNodes()
            .then(() => console.log("Nodes loaded"))
            .catch(() => console.log("Nodes failed to load"))
        fetchReplication()
            .then(() => console.log("Replication fetched"))
            .catch(() => console.log("Failed to fetch replication"))
    }, []);

    async function refreshNodes() {
        try {
            setLoading(true);
            setError(null);
            const data = await getNodes();
            setNodes(data);
        } catch (err: any) {
            setError(err?.message ?? "Failed to load nodes");
        } finally {
            setLoading(false);
        }
    }

    async function fetchReplication() {
        try {
            setRepLoading(true);
            setRepError(null);
            const r = await getReplication()
            setReplicationState(r);
        } catch(err: any) {
            setRepError(err?.message ?? "Failed to load replication")
        } finally {
            setRepLoading(false)
        }
    }

    async function onAddNode(e: React.FormEvent) {
        e.preventDefault();
        const id = newNode.trim()
        if (!id) return;

        try {
            setError(null);
            await addNode(id);
            setNewNode("");
            await refreshNodes()
        } catch (err: any) {
            setError(err?.message ?? "Failed to add node")
        }
    }

    async function onLookup(e: React.FormEvent) {
        e.preventDefault();
        const k = lookupKey.trim()

        if (!k) return

        try {
            setLookupError(null);
            setLookupLoading(true);
            const res = await lookup(k);
            setLookupOwners(res.owners);
        } catch(err: any) {
            setLookupOwners(null);
            setLookupError(err?.message ?? "Lookup Failed");
        } finally {
            setLookupLoading(false);
        }
    }

    async function onSetReplication(e: React.FormEvent) {
        e.preventDefault();
        const val = replication;
        if (!Number.isFinite(val) || val < 1) {
            setRepError("Replication must be an integer >= 1");
            return;
        }
        try {
            setRepError(null);
            setRepLoading(true);
            const newR = await setReplication(val);
            setReplicationState(newR);

            if (lookupKey.trim()) {
                try {
                    const res = await lookup(lookupKey.trim());
                    setLookupOwners(res.owners);
                } catch {
                    // ignore
                }
            }
        } catch (err: any) {
            setRepError(err?.message ?? "Failed to set replication");
        } finally {
            setRepLoading(false);
        }
    }

    async function onDeleteNode(id: string) {
        try {
            setDeletingId(id);
            setError(null);
            await deleteNode(id);
            await refreshNodes();
        } catch (err: any) {
            setError(err?.message ?? `Failed to delete ${id}`);
        } finally {
            setDeletingId(null);
        }
    }

    return (
        <div className="mx-auto max-w-3xl px-4 py-8">
            <h1 className="mb-2 text-2xl font-semibold">Consistent Hashing - Dashboard (v1)</h1>
            <p className="mt-0 text-sm text-gray-600">
                List nodes and add a node. We'll add lookups & replication next.
            </p>
            <section className="mt-6">
                <h2 className="mb-2 text-xl font-medium">Nodes</h2>
                <form onSubmit={onAddNode} className="mb-4 flex gap-2">
                    <input
                        value={newNode}
                        className="flex-1 rounded-md border border-gray-300 px-3 py-2 outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-500"
                        placeholder="e.g. node-a"
                        onChange={(e) => setNewNode(e.target.value)}
                    />
                    <button
                        className="rounded-md bg-blue-600 px-3 py-2 text-white transition-colors hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-50"
                        type="submit"
                        disabled={!newNode.trim()}
                    >
                        Add
                    </button>
                </form>
                {loading ? (
                    <div className="text-sm text-gray-500">Loading nodes...</div>
                ) : error ? (
                    <div className="text-sm text-red-600">{error}</div>
                ) : nodes.length === 0 ? (
                    <div className="text-sm text-gray-500">No nodes yet. Add one above</div>
                ) : (
                    <ul className="space-y-1">
                        {nodes.map((n) => (
                            <li key={n} className="flex items-center justify-between reounded-md border border-gray-200 px-3 py-2">
                                <span className="font-mono">{n}</span>
                                <button
                                    onClick={() => onDeleteNode(n)}
                                    disabled={deletingId === n}
                                    className="rounded-md bg-red-600 px-2 py-1 text-sm text-white transition-colors hover:bg-red-700 disabled:cursor-not-allowed disabled:opacity-50">
                                    {deletingId === n ? "Deleting..." : "Delete"}
                                </button>
                            </li>
                        ))}
                    </ul>
                )}
            </section>
            <section className="mt-10">
                <h2 className="mb-2 text-xl font-medium">Lookup</h2>
                <p className="mb-3 text-sm text-gray-600">
                    Enter a key (e.g., <span className="font-mono">user:123</span>) to see which node owns it
                </p>
                <form onSubmit={onLookup} className="mb-4 flex gap-2">
                    <input
                        value={lookupKey}
                        onChange={(e) => setLookupKey(e.target.value)}
                        placeholder="e.g. user:123"
                        aria-label="Key"
                        type="text"
                        className="flex-1 rounded-md border border-gray-300 px-3 py-2 outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-500"
                    />
                    <button className="rounded-md bg-indigo-600 px-3 py-2 text-white transition-colors hover:bg-indigo-700 disabled:cursor-not-allowed disabled:opacity-50">
                        {lookupLoading ? "Looking..." : "Lookup"}
                    </button>
                </form>
                {lookupError && <div className="text-sm text-red-600">{lookupError}</div>}
                {lookupOwners && (
                    <div className="rounded-md border border-gray-200 p-3">
                        <div className="text-sm text-gray-700">Owners:</div>
                        <ul className="mt-1 list-dist space-y-1 pl-5">
                            {lookupOwners.map((o) => (
                                <li key={o} className="font-mono">{o}</li>
                            ))}
                        </ul>
                    </div>
                )}
            </section>
            <section className="mt-10">
                <h2 className="mb-2 text-xl font-medium">Replication</h2>
                <p className="mb-3 text-sm text-gray-600">
                    Number of <em>distinct</em> owners returned per key
                </p>
                <form onSubmit={onSetReplication} className="mb-2 flex items-center gap-2">
                    <input
                        type="number"
                        min={1}
                        value={String(replication)}
                        onChange={(e) => setReplicationState(parseInt(e.target.value))}
                        aria-label="Replication"
                        className="w-28 rounded-md border border-gray-300 px-3 py-2 outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-500"
                    />
                    <button
                        type="submit"
                        disabled={repLoading}
                        className="rounded-md bg-emerald-600 px-3 py-2 text-white transition-colors hover:bg-emerald-700 disabled:cursor-not-allowed disabled:opacity-50">
                        {repLoading ? "Saving..." : "Set"}
                    </button>
                    <span className="text-sm text-gray-600">
                        Current: <span className="font-mono">{replication}</span>
                    </span>
                </form>
                {repError && <div className="text-sm text-red-600">{repError}</div>}
            </section>
        </div>
    )
}
