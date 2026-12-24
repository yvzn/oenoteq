import { db } from '../db/localDb'

// Waits for the local store to go idle instead of guessing how many event-loop turns it needs:
// on a busy machine a single IndexedDB round trip can outlast any fixed count.

let activeTransactions = 0

const prototype = IDBDatabase.prototype
const originalTransaction = prototype.transaction

prototype.transaction = function (this: IDBDatabase, ...args: Parameters<IDBDatabase['transaction']>) {
  const transaction = originalTransaction.apply(this, args)
  activeTransactions++
  let finished = false
  const finish = () => {
    if (finished) return
    finished = true
    activeTransactions--
  }
  // An aborted transaction fires `abort`, a committed one `complete`.
  transaction.addEventListener('complete', finish)
  transaction.addEventListener('abort', finish)
  return transaction
}

// Turns with no open transaction that count as idle: enough for a resolved request to start
// the next read, and for a live query to notice a write and re-run.
const QUIET_TURNS = 10

export async function settle(): Promise<void> {
  // The first open upgrades the schema outside of `transaction()`.
  await db.open()
  for (let quiet = 0; quiet < QUIET_TURNS; ) {
    await new Promise((resolve) => setTimeout(resolve, 0))
    quiet = activeTransactions === 0 ? quiet + 1 : 0
  }
}
