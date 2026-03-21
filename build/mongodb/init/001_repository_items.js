db = db.getSiblingDB('go_prototype');

db.repository_items.updateOne(
  { id: '1' },
  { $set: { id: '1', title: 'First mongo item' } },
  { upsert: true }
);

db.repository_items.updateOne(
  { id: '2' },
  { $set: { id: '2', title: 'Second mongo item' } },
  { upsert: true }
);

