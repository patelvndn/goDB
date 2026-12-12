# goDB Notes

Where I went wrong. Any bugs I had and how I fixed them.
Documenting my understanding of databases and their components from zero to one.
Also my experience in go as I try to get a lot better at it.

### Pager

---

1. Learning how to program in go, I had the `seek()` function return values not be assigned to any variables therefore, I never knew it was running incorrectly. `_, err := file.seek(...)` is the correct usage, `file.seek(...)` was how I was using it. Any error I got just got lost and I never knew I was mixing up the parameters

2. What happens when a file crashes midwrite and we write a dirty page. I fixed it by having a copy/candidate of the page that we flush first and if any error arises we don't commit it to the file. Basically the lesson learned is to not to destroy any old data during an update.

3. I deliberately held off on implementing concurrency into the Pager, I want to build the B-tree module first before I try adding more complexity. Concurrency will be a later issue to worry about

### B-Tree

---

1. Found a bug with how I was splitting nodes in a B-tree. I was aliasing the nodes slices of children and keys. Slice aliasing views back into the same slice. It doesn't create a copy if for whatever we write to the rightmost index of the left array it could overwrite or corrupt the right arrays keys and index

2. Found a bug where if we needed to add to the rightmost child on a non leaf node, it would error out since index would be > len(children). The issue was that I wasn't creating the left child nodes correctly which led to off by one error.

3. Nice resource to visualize how btrees and b+trees work: Check out the [btree](https://www.btree.app) and [b+tree](https://bplustree.app). Made by [Ben Dicken](https://www.youtube.com/@benjdicken)! A database expert! In this project we are using a btree (mainly because it's simpler) but databases like Postgres and MySQL use b+tree's

4. TODO: Errors are not handled gracefully. When an error occurs deep in the tree, it will immediately return the error up the recrusive call but will not undo work done already. A potential fix could be to make a copy and edit that copy. If there was error rollback otherwise point btree to new copy (could be issue if we have a large btree).

5. Needed a fill method for the Btree, I wasn't handling the case when inner nodes got too small and didn't have enough keys to support. The fill method is quite complicated and has a lot of edge cases. Removing was by far the most difficult part about implementing the b-tree. I also had trouble testing so I added a simple pretty print method to help with debugging.

### Linking Pager - Btree

---

1. It's hard to conceptualize how to link the Btree to the pager? Does each ID corresponed to a page? Does each node have it's own page. How do I determine the optimal page size. Will need to do a bit more research as I move forward.

2. I started working on the encoding and decoding of node structs into an array of bytes. I decided to use LittleEndian encoding for conversion reasons. Althought I believe it doesn't really matter which one I used. Go has a binary/encoding package which helps a lot. The design I'm following can be seen in design/v1

3. I have got myself into a large mess with the encoding logic. I'm repeatedly decoding the bytes back into Node characters and rewriting everything to match. I believe there is a better way to do this and I'm going to see if theres a way I can make this a lot easier.

4. I'm giving myself a proper finish line now... a key value store, slotted pages, and a b-tree index. I switched to using slotted pages since it was alot easier for variable length data. This also lets me decode key data into `[]byte` so that a higher level package can decode it furhter into what it actually should be

5. Found a bug where I didn't update the header after calculating the free pointer nodes after encoding the keys and values. 

6. Found a bug where I didn't update the page ID after decoding so it resulted in Zero. which is a sentinel page reserved for metadata... It was getting rewritten to each time so there was data loss.

7. Upgraded to go 1.27 so I could use a debugger and found a lot of errors:
  - fix the fill method since it tries to get left and right siblings for nodes that might not have them 
  - insert writes an overfull node BEFORE split... check if overflow then split first then write
  - errors are swallowed everywhere
  - maxKey and minKey need to return the values associated with it as well 
  - persist root page ID ß∫

  8. Had an type casting error in the pager... I get new allocated pageID by taking the entire file size and then divide it by page size and take that number + 1 to get the page ID. All pageIds are uint16 with max size ~64k bytes but the total fileSize was 69k bytes so it overflowed and made the math off. 
  - This needs to be redesigned later.
  - Also I tested with 10k inserts and it took 8 sec which seems very long, and 100k took even longer (~5 min), will need to investigate later


### Schema / orchestration 

1. Need a good way to incorporate a sql like language, so do I implement the schema first or the language with AST and such... ?
  a. I think i'll implement the schema <-> data model first
  b. see excalidraw link for lld
