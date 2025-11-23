export default function GlassSlices() {
  const slices = new Array(30).fill(null);

  return (
    <div className="pointer-events-none absolute inset-0 -z-10 flex overflow-hidden">
      {slices.map((_, idx) => (
        <div
          key={idx}
          className={`h-full flex-1 border-x border-gray-800/5 bg-gray-100/5 transition duration-300 backdrop-blur`}
        />
      ))}
    </div>
  );
}
