type PostItem = {
    id: number;
    title: string;
    body: string;
}

type Props = {
    posts: PostItem[]
}

export default function PostsIndex({ posts }: Props) {
    return (
    <main className="p-6 space-y-4">
      <h1 className="text-xl font-semibold">Posts</h1>
      <ul className="space-y-3">
        {posts.map((post) => (
          <li key={post.id} className="border p-3 rounded">
            <h2 className="font-medium">{post.title}</h2>
            <p className="text-sm text-gray-600">{post.body}</p>
          </li>
        ))}
      </ul>
    </main>
  );
}