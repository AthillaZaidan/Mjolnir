export default function About() {
  return (
    <div className="mx-auto max-w-5xl px-4 py-8 overflow-y-auto min-h-svh hide-scrollbar">
      <div className="mt-16 mb-4 flex flex-col items-baseline justify-between">
        <h1>About</h1>
        <p className="mb-2">This project is made by:</p>
        <div className="w-full overflow-x-auto">
          <table className="w-full table-auto border-separate border-spacing-y-2 text-left font-medium bg-white/5 rounded-lg">
            <tbody className="**:px-4 **:py-2">
              <tr>
                <td>13524034</td>
                <td>Jason Edward Salim</td>
                <td>Frontend & DevOps</td>
              </tr>
              <tr>
                <td>13524037</td>
                <td>Nicholas Wise Saragih Sumbayak</td>
                <td>Backend Developer</td>
              </tr>
              <tr>
                <td>13524068</td>
                <td>Athilla Zaidan Zidna Fann</td>
                <td>Documentation & QA</td>
              </tr>
            </tbody>
          </table>
        </div>

        <div className="w-full mt-12 bg-glass p-6 rounded-xl text-justify">
          {/* <h3 className="mb-4">About Mjolnir</h3> */}
          <div className="space-y-4 text-base leading-relaxed">
            <p>
              <span className="font-semibold">Mjolnir</span> is a digital
              library system that leverages advanced linear algebra techniques
              to provide intelligent book search and recommendations. Built as
              part of the IF2123 Linear Algebra & Geometry course project, it
              demonstrates the practical application of matrix decomposition
              methods, specifically Singular Value Decomposition, in real-world
              information retrieval systems.
            </p>
            <p>The system implements two powerful search methods:</p>
            <ul className="list-disc list-inside ml-4 space-y-2">
              <li>
                <span className="font-semibold">Image-based Search</span> using{" "}
                <span className="font-semibold">
                  Principal Component Analysis (PCA)
                </span>{" "}
                over book covers to reduce dimensions while still retaining
                important variance, allowing for quick retrieval.
              </li>
              <li>
                <span className="font-semibold">Text-based Search</span> using{" "}
                <span className="font-semibold">
                  Latent Semantic Analysis (LSA)
                </span>{" "}
                to understand the semantic meaning of book content and provide
                relevant recommendations.
              </li>
            </ul>
            <p>
              By reducing high-dimensional data into meaningful
              lower-dimensional representations, Mjolnir can efficiently process
              and compare a collection of over 500 books, delivering accurate
              search results and personalized recommendations in real-time.
            </p>

            <div className="mt-2 pt-2 ">
              <h4 className="mb-4 font-semibold text-2xl md:text-3xl">
                Technology Stack
              </h4>
              <div className="space-y-4">
                <div>
                  <p className="font-semibold mb-2">Backend</p>
                  <p className="ml-4">
                    Built with <span className="font-semibold">Go</span> for
                    high-performance concurrent processing, utilizing{" "}
                    <span className="font-semibold">Gonum</span> for matrix
                    operations and implementing custom SVD algorithms with
                    worker pool patterns for parallel text and image processing.
                  </p>
                </div>
                <div>
                  <p className="font-semibold mb-2">Frontend</p>
                  <p className="ml-4">
                    Modern web interface built with{" "}
                    <span className="font-semibold">React</span> and{" "}
                    <span className="font-semibold">TypeScript</span>, using{" "}
                    <span className="font-semibold">Vite</span> for fast builds,{" "}
                    <span className="font-semibold">TailwindCSS</span> for
                    styling, <span className="font-semibold">React Router</span>{" "}
                    for navigation, and{" "}
                    <span className="font-semibold">Framer Motion</span> for
                    smooth animations.
                  </p>
                </div>
                <div>
                  <p className="font-semibold mb-2">Deployment</p>
                  <p className="ml-4 *:font-semibold">
                    <span>Docker</span> containerization running with{" "}
                    <span>Nginx</span>.
                  </p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
