import { customView } from '@/records/custom';
import Stock, { type Props } from '@/records/stock/Index';

/** The screen of a table's records: its own in pages/Custom/<slug>/Index.tsx when there is one, else the stock one. */
export default function Index(props: Props) {
    const Custom = customView<Props>('Index', props.bread.slug);

    return Custom ? <Custom {...props} /> : <Stock {...props} />;
}
